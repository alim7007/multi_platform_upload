package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/internal/config"
	"github.com/alim7007/youtube_project/internal/conversation"
	"github.com/alim7007/youtube_project/internal/youtube"
)

func main() {
	// Command line flags
	conversationPath := flag.String("conversation", "conversation.json", "Path to conversation.json")
	configPath := flag.String("config", "config.json", "Path to config.json")
	flag.Parse()

	// Get video ID from arguments
	if len(flag.Args()) < 1 {
		fmt.Println("❌ Usage: go run cmd/poster/main.go [options] <VIDEO_ID>")
		fmt.Println("\nOptions:")
		fmt.Println("  -conversation string")
		fmt.Println("        Path to conversation.json (default \"conversation.json\")")
		fmt.Println("  -config string")
		fmt.Println("        Path to config.json (default \"config.json\")")
		fmt.Println("\nExamples:")
		fmt.Println("  go run cmd/poster/main.go dQw4w9WgXcQ")
		fmt.Println("  go run cmd/poster/main.go -conversation bot_data/user_123.json dQw4w9WgXcQ")
		os.Exit(1)
	}

	videoID := flag.Args()[0]
	fmt.Printf("🎬 Video ID: %s\n", videoID)
	fmt.Println(strings.Repeat("─", 60))

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("❌ Invalid config: %v", err)
	}

	// Load conversation (from specified path)
	conv, err := conversation.Load(*conversationPath)
	if err != nil {
		log.Fatalf("❌ Failed to load conversation from %s: %v", *conversationPath, err)
	}

	if err := conv.Validate(); err != nil {
		log.Fatalf("❌ Invalid conversation: %v", err)
	}

	// Display statistics
	stats := conv.GetStatistics()
	fmt.Printf("\n📊 Comment Statistics:\n")
	fmt.Printf("   • Total comments: %d\n", stats["total"])
	fmt.Printf("   • Top-level: %d | Replies: %d\n", stats["top_level"], stats["replies"])
	fmt.Printf("   • With @mentions: %d\n", stats["with_mentions"])
	fmt.Printf("   • Delay: %d seconds\n", cfg.YouTube.DelayBetweenCommentsSeconds)
	
	fmt.Printf("\n👥 Comments per account:\n")
	for _, account := range cfg.YouTube.Accounts {
		count := stats[fmt.Sprintf("account_%s", account.Email)]
		fmt.Printf("   • %s: %d comments\n", account.Email, count)
	}
	
	fmt.Println("\n" + strings.Repeat("─", 60))

	// Create YouTube clients and get usernames
	clients := make(map[string]*youtube.Client)
	channelNames := make(map[string]string)
	postedIDs := make(map[string]string)
	
	fmt.Println("\n🔐 Authenticating accounts...")
	for _, account := range cfg.YouTube.Accounts {
		tokenPath := filepath.Join(cfg.YouTube.TokensDirectory, account.TokenFile)
		client, err := youtube.NewClient(cfg.YouTube.CredentialsFile, tokenPath, account.Email)
		if err != nil {
			log.Fatalf("❌ Failed to create client for %s: %v", account.Email, err)
		}
		
		channel, err := client.GetChannelInfo()
		if err != nil {
			log.Printf("⚠️  Warning: Could not verify %s: %v", account.Email, err)
		} else {
			fmt.Printf("   ✅ %s (Channel: %s)\n", account.Email, channel.Snippet.Title)
			
			channelName, err := client.GetChannelName()
			if err == nil && channelName != "" {
				channelNames[account.Email] = channelName
				fmt.Printf("      Username: %s\n", channelName)
			} else {
				channelNames[account.Email] = "@" + channel.Snippet.Title
				fmt.Printf("      Username: %s (using title)\n", channelNames[account.Email])
			}
		}
		
		clients[account.Email] = client
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("\n🚀 Starting to post comments...")
	fmt.Println()

	// Post comments in order
	postOrder := conv.GetPostOrder()
	totalComments := len(postOrder)
	successCount := 0
	failureCount := 0

	for i, comment := range postOrder {
		client, exists := clients[comment.Account]
		if !exists {
			log.Printf("⚠️  [%d/%d] Skipping %s: account not configured", 
				i+1, totalComments, comment.ID)
			failureCount++
			continue
		}

		// Visual indent for replies
		indent := ""
		arrow := ""
		if comment.Parent != nil {
			indent = "  "
			arrow = "↳ "
		}

		fmt.Printf("[%d/%d] %s%s💬 %s (%s)\n", 
			i+1, totalComments, indent, arrow, comment.Account, comment.ID)
		
		// Prepare text with mention
		textToPost := comment.Text
		if comment.Mention != nil && *comment.Mention != "" {
			mentionName := channelNames[*comment.Mention]
			if mentionName == "" {
				parts := strings.Split(*comment.Mention, "@")
				mentionName = "@" + parts[0]
			}
			
			if !strings.Contains(textToPost, "@") {
				textToPost = mentionName + " " + textToPost
			}
			
			fmt.Printf("%s     [Mentioning: %s]\n", indent, mentionName)
		}
		
		displayText := textToPost
		if len(displayText) > 100 {
			displayText = displayText[:97] + "..."
		}
		fmt.Printf("%s     \"%s\"\n", indent, displayText)

		var commentID string
		var err error

		if comment.Parent == nil {
			// Post top-level
			commentID, err = client.PostTopLevelComment(videoID, textToPost)
			if err != nil {
				fmt.Printf("%s     ❌ Failed: %v\n\n", indent, err)
				failureCount++
				continue
			}
			fmt.Printf("%s     ✅ Posted as top-level (ID: %s)\n", indent, commentID[:8]+"...")
		} else {
			// Post reply
			parentID, exists := postedIDs[*comment.Parent]
			if !exists {
				fmt.Printf("%s     ❌ Failed: parent '%s' was not posted\n\n", indent, *comment.Parent)
				failureCount++
				continue
			}

			commentID, err = client.PostReply(parentID, textToPost)
			if err != nil {
				fmt.Printf("%s     ❌ Failed: %v\n\n", indent, err)
				failureCount++
				continue
			}
			fmt.Printf("%s     ✅ Posted as reply to %s (ID: %s)\n", 
				indent, *comment.Parent, commentID[:8]+"...")
		}

		postedIDs[comment.ID] = commentID
		successCount++

		// Delay
		if i < totalComments-1 && cfg.YouTube.DelayBetweenCommentsSeconds > 0 {
			fmt.Printf("\n%s⏳ Waiting %d seconds...\n\n", indent, cfg.YouTube.DelayBetweenCommentsSeconds)
			time.Sleep(time.Duration(cfg.YouTube.DelayBetweenCommentsSeconds) * time.Second)
		} else {
			fmt.Println()
		}
	}

	// Summary
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("\n📈 Summary:\n")
	fmt.Printf("   • Total: %d\n", totalComments)
	fmt.Printf("   • Success: %d ✅\n", successCount)
	if failureCount > 0 {
		fmt.Printf("   • Failed: %d ❌\n", failureCount)
	}
	
	if successCount == totalComments {
		fmt.Println("\n🎉 All comments posted!")
	} else if successCount > 0 {
		fmt.Printf("\n⚠️  Partial: %d/%d posted\n", successCount, totalComments)
	} else {
		fmt.Println("\n❌ No comments posted")
	}
	
	fmt.Printf("\n🔗 View: https://www.youtube.com/watch?v=%s\n", videoID)
}