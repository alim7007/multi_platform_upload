package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/alim7007/youtube_project/internal/conversation"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run tools/visualize/main.go <conversation.json>")
		os.Exit(1)
	}

	// Load conversation
	conv, err := conversation.Load(os.Args[1])
	if err != nil {
		fmt.Printf("Error loading conversation: %v\n", err)
		os.Exit(1)
	}

	// Validate conversation
	if err := conv.Validate(); err != nil {
		fmt.Printf("Invalid conversation: %v\n", err)
		os.Exit(1)
	}
	// Display header
	fmt.Println("\n" + strings.Repeat("═", 70))
	fmt.Println("          📊 CONVERSATION STRUCTURE VISUALIZATION")
	fmt.Println(strings.Repeat("═", 70))
	// Display statistics
	stats := conv.GetStatistics()
	fmt.Printf("\n📈 Statistics:\n")
	fmt.Printf("   • Total comments: %d\n", stats["total"])
	fmt.Printf("   • Top-level: %d | Replies: %d\n", stats["top_level"], stats["replies"])
	fmt.Printf("   • With @mentions: %d\n", stats["with_mentions"])

	// Account breakdown
	fmt.Printf("\n👥 Comments by Account:\n")
	accounts := make(map[string]int)
	for _, comment := range conv.Comments {
		accounts[comment.Account]++
	}
	for account, count := range accounts {
		fmt.Printf("   • %s: %d\n", account, count)
	}

	fmt.Println("\n" + strings.Repeat("─", 70))
	fmt.Println("\n🌳 Comment Structure:")
	fmt.Println()

	// Display structure (simple 2-level view)
	for _, comment := range conv.Comments {
		if comment.Parent == nil {
			// Top-level
			fmt.Printf("├── [%s] %s\n", comment.ID, shortenEmail(comment.Account))
			fmt.Printf("│   📝 \"%s\"\n", truncate(comment.Text, 60))

			// Find replies
			for _, reply := range conv.Comments {
				if reply.Parent != nil && *reply.Parent == comment.ID {
					mentionTag := ""
					if reply.Mention != nil {
						mentionTag = fmt.Sprintf(" [mentions @%s]", shortenEmail(*reply.Mention))
					}
					fmt.Printf("│\n│   ↳ [%s] %s%s\n", reply.ID, shortenEmail(reply.Account), mentionTag)
					fmt.Printf("│       \"%s\"\n", truncate(reply.Text, 56))
				}
			}
			fmt.Println("│")
		}
	}

	fmt.Println(strings.Repeat("═", 70))

	// Posting order
	fmt.Println("\n📋 Posting Order:")
	order := conv.GetPostOrder()
	for i, comment := range order {
		indent := ""
		if comment.Parent != nil {
			indent = "  "
		}
		fmt.Printf("%3d. %s[%s] %s\n", i+1, indent, comment.ID, truncate(comment.Text, 50))
	}

	fmt.Println()
}

func shortenEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) > 0 && len(parts[0]) > 15 {
		return parts[0][:12] + "...@" + parts[1]
	}
	return email
}

func truncate(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-3] + "..."
}