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

	// Load conversation using the existing parser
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

	// Build tree
	tree, err := conv.BuildTree()
	if err != nil {
		fmt.Printf("Error building tree: %v\n", err)
		os.Exit(1)
	}
	
	// Display header
	fmt.Println("\n" + strings.Repeat("═", 80))
	fmt.Println("                     📊 CONVERSATION STRUCTURE VISUALIZATION")
	fmt.Println(strings.Repeat("═", 80))
	
	// Display statistics
	stats := tree.GetStatistics()
	fmt.Printf("\n📈 Statistics:\n")
	fmt.Printf("   • Total comments: %d\n", stats["total"])
	fmt.Printf("   • Top-level comments: %d\n", stats["top_level"])
	fmt.Printf("   • Maximum depth: %d levels\n", stats["max_depth"])
	
	// Display account breakdown
	fmt.Printf("\n👥 Comments by Account:\n")
	accounts := make(map[string]int)
	for _, node := range tree.ByID {
		accounts[node.Comment.Account]++
	}
	for account, count := range accounts {
		fmt.Printf("   • %s: %d comments\n", account, count)
	}
	
	fmt.Println("\n" + strings.Repeat("─", 80))
	fmt.Println("\n🌳 Comment Tree:")
	fmt.Println("")
	
	// Display tree
	for i, node := range tree.TopLevel {
		displayNode(node, "", i == len(tree.TopLevel)-1)
	}
	
	fmt.Println("\n" + strings.Repeat("═", 80))
	
	// Show posting order
	fmt.Println("\n📋 Posting Order:")
	order := tree.GetPostOrder()
	for i, node := range order {
		indent := strings.Repeat("  ", node.Level)
		fmt.Printf("%3d. %s[%s] %s\n", i+1, indent, node.Comment.ID, truncate(node.Comment.Text, 50))
	}
	
	fmt.Println()
}

func displayNode(node *conversation.TreeNode, prefix string, isLast bool) {
	// Choose the connector
	connector := "├── "
	if isLast {
		connector = "└── "
	}
	
	// Format the account name (shortened for readability)
	account := node.Comment.Account
	if len(account) > 20 {
		atIndex := strings.Index(account, "@")
		if atIndex > 0 && atIndex < len(account) {
			account = account[:atIndex] + "@..."
		}
	}
	
	// Format the text (truncate if too long)
	text := truncate(node.Comment.Text, 50)
	
	// Display the node
	fmt.Printf("%s%s[%s] %s\n", prefix, connector, node.Comment.ID, account)
	fmt.Printf("%s    📝 \"%s\"\n", prefix, text)
	
	// Prepare prefix for children
	childPrefix := prefix
	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}
	
	// Display replies
	for i, reply := range node.Replies {
		if len(node.Replies) > 0 && i < len(node.Replies) {
			fmt.Println(prefix + "│")
		}
		displayNode(reply, childPrefix, i == len(node.Replies)-1)
	}
}

func truncate(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-3] + "..."
}