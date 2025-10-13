package main

import (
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
	if len(os.Args) < 2 {
		fmt.Println("❌ Usage: go run cmd/poster/main.go <VIDEO_ID>")
		fmt.Println("Example: go run cmd/poster/main.go dQw4w9WgXcQ")
		fmt.Println("\n💡 To get video ID from YouTube URL:")
		fmt.Println("   https://youtube.com/shorts/dQw4w9WgXcQ  → dQw4w9WgXcQ")
		fmt.Println("   https://www.youtube.com/watch?v=dQw4w9WgXcQ → dQw4w9WgXcQ")
		os.Exit(1)
	}

	videoID := os.Args[1]
	fmt.Printf("🎬 Video ID: %s\n", videoID)
	fmt.Println(strings.Repeat("─", 60))

	// Load configuration
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("❌ Invalid config: %v", err)
	}

	// Load conversation
	conv, err := conversation.Load(cfg.ConversationFile)
	if err != nil {
		log.Fatalf("❌ Failed to load conversation: %v", err)
	}

	if err := conv.Validate(); err != nil {
		log.Fatalf("❌ Invalid conversation: %v", err)
	}

	// Build comment tree
	tree, err := conv.BuildTree()
	if err != nil {
		log.Fatalf("❌ Failed to build comment tree: %v", err)
	}

	// Display statistics
	stats := tree.GetStatistics()
	fmt.Printf("\n📊 Comment Statistics:\n")
	fmt.Printf("   • Total comments: %d\n", stats["total"])
	fmt.Printf("   • Top-level comments: %d\n", stats["top_level"])
	fmt.Printf("   • Maximum nesting depth: %d levels\n", stats["max_depth"])
	fmt.Printf("   • Delay between comments: %d seconds\n", cfg.DelayBetweenCommentsSeconds)
	
	// Show comment distribution by account
	fmt.Printf("\n👥 Comments per account:\n")
	for _, account := range cfg.Accounts {
		count := stats[fmt.Sprintf("account_%s", account.Email)]
		fmt.Printf("   • %s: %d comments\n", account.Email, count)
	}
	
	fmt.Println("\n" + strings.Repeat("─", 60))

	// Create YouTube clients for each account
	clients := make(map[string]*youtube.Client)
	channelNames := make(map[string]string)
	
	fmt.Println("\n🔐 Authenticating accounts...")
	for _, account := range cfg.Accounts {
		tokenPath := filepath.Join(cfg.TokensDirectory, account.TokenFile)
		client, err := youtube.NewClient(cfg.CredentialsFile, tokenPath, account.Email)
		if err != nil {
			log.Fatalf("❌ Failed to create client for %s: %v", account.Email, err)
		}
		
		// Verify authentication by getting channel info
		channel, err := client.GetChannelInfo()
		if err != nil {
			log.Printf("⚠️  Warning: Could not verify %s: %v", account.Email, err)
		} else {
			fmt.Printf("   ✅ %s (Channel: %s)\n", account.Email, channel.Snippet.Title)
			
			// NEW: Get YouTube channel name/handle
			channelName, err := client.GetChannelName()
			if err == nil && channelName != "" {
				channelNames[account.Email] = channelName
				fmt.Printf("      Username: %s\n", channelName)
			} else {
				// Fallback: use channel title with @
				channelNames[account.Email] = "@" + channel.Snippet.Title
				fmt.Printf("      Username: %s (using channel title)\n", channelNames[account.Email])
			}
		}
		
		clients[account.Email] = client
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("\n🚀 Starting to post comments...")
	fmt.Println()

	// Post comments in order
	postOrder := tree.GetPostOrder()
	totalComments := len(postOrder)
	successCount := 0
	failureCount := 0

	for i, node := range postOrder {
		client, exists := clients[node.Comment.Account]
		if !exists {
			log.Printf("⚠️  [%d/%d] Skipping comment %s: account %s not configured", 
				i+1, totalComments, node.Comment.ID, node.Comment.Account)
			failureCount++
			continue
		}

		// Create visual indent based on nesting level
		indent := strings.Repeat("  ", node.Level)
		arrow := ""
		if node.Level > 0 {
			arrow = "↳ "
		}

		// Display comment info
		fmt.Printf("[%d/%d] %s%s💬 %s (%s)\n", 
			i+1, totalComments, indent, arrow, node.Comment.Account, node.Comment.ID)
		
		// Prepare text to post
		textToPost := node.Comment.Text
		
		// NEW: If this comment has a mention, add it to the text
		if node.Comment.Mention != nil && *node.Comment.Mention != "" {
			mentionName := channelNames[*node.Comment.Mention]
			if mentionName == "" {
				// Fallback: extract username from email
				parts := strings.Split(*node.Comment.Mention, "@")
				mentionName = "@" + parts[0]
			}
			
			// Only add mention if not already in text
			if !strings.Contains(textToPost, mentionName) && !strings.Contains(textToPost, "@") {
				textToPost = mentionName + " " + textToPost
			}
			
			fmt.Printf("%s     [Mentioning: %s]\n", indent, mentionName)
		}
		
		// Truncate text for display if too long
		displayText := textToPost
		if len(displayText) > 100 {
			displayText = displayText[:97] + "..."
		}
		fmt.Printf("%s     \"%s\"\n", indent, displayText)

		var commentID string
		var err error

		if node.Comment.Parent == nil {
			// Post top-level comment
			commentID, err = client.PostTopLevelComment(videoID, textToPost)
			if err != nil {
				fmt.Printf("%s     ❌ Failed to post: %v\n\n", indent, err)
				failureCount++
				continue
			}
			fmt.Printf("%s     ✅ Posted as top-level comment (ID: %s)\n", indent, commentID[:8]+"...")
		} else {
			// Find parent's posted ID
			parentPostedID, exists := tree.GetPostedID(*node.Comment.Parent)
			if !exists {
				fmt.Printf("%s     ❌ Failed: parent comment '%s' was not posted\n\n", 
					indent, *node.Comment.Parent)
				failureCount++
				continue
			}

			// Post as reply
			commentID, err = client.PostReply(parentPostedID, textToPost)
			if err != nil {
				fmt.Printf("%s     ❌ Failed to post reply: %v\n\n", indent, err)
				failureCount++
				continue
			}
			fmt.Printf("%s     ✅ Posted as reply to %s (ID: %s)\n", 
				indent, *node.Comment.Parent, commentID[:8]+"...")
		}

		// Store the posted comment ID
		tree.SetPostedID(node.Comment.ID, commentID)
		successCount++

		// Wait before next comment (except for the last one)
		if i < totalComments-1 && cfg.DelayBetweenCommentsSeconds > 0 {
			fmt.Printf("\n%s⏳ Waiting %d seconds before next comment...\n\n", 
				strings.Repeat(" ", len(indent)), cfg.DelayBetweenCommentsSeconds)
			time.Sleep(time.Duration(cfg.DelayBetweenCommentsSeconds) * time.Second)
		} else {
			fmt.Println()
		}
	}

	// Display summary
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("\n📈 Summary:\n")
	fmt.Printf("   • Total comments: %d\n", totalComments)
	fmt.Printf("   • Successfully posted: %d ✅\n", successCount)
	if failureCount > 0 {
		fmt.Printf("   • Failed to post: %d ❌\n", failureCount)
	}
	
	if successCount == totalComments {
		fmt.Println("\n🎉 All comments posted successfully!")
	} else if successCount > 0 {
		fmt.Printf("\n⚠️  Partially completed: %d/%d comments posted\n", successCount, totalComments)
	} else {
		fmt.Println("\n❌ Failed to post any comments")
	}
	
	// Show video URL for convenience
	fmt.Printf("\n🔗 View comments at: https://www.youtube.com/watch?v=%s\n", videoID)
}