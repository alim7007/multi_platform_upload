package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// OldFormat represents the old conversation structure
type OldFormat struct {
	Conversation []map[string]string `json:"conversation"`
}

// Comment represents the new comment structure
type Comment struct {
	ID      string  `json:"id"`
	Parent  *string `json:"parent"`
	Account string  `json:"account"`
	Text    string  `json:"text"`
}

// NewFormat represents the new conversation structure
type NewFormat struct {
	Comments []Comment `json:"comments"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run convert_conversation.go <input_file> [output_file]")
		fmt.Println("If output_file is not specified, it will be saved as conversation_new.json")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := "conversation_new.json"
	if len(os.Args) >= 3 {
		outputFile = os.Args[2]
	}

	// Read the old format
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	var oldFormat OldFormat
	if err := json.Unmarshal(data, &oldFormat); err != nil {
		fmt.Printf("Error parsing old format: %v\n", err)
		os.Exit(1)
	}

	// Convert to new format
	newFormat := convertToNewFormat(oldFormat)

	// Save the new format
	output, err := json.MarshalIndent(newFormat, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling new format: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputFile, output, 0644); err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Successfully converted %d messages to new format\n", len(newFormat.Comments))
	fmt.Printf("📁 Saved to: %s\n", outputFile)
	
	// Show statistics
	topLevel := 0
	replies := 0
	for _, comment := range newFormat.Comments {
		if comment.Parent == nil {
			topLevel++
		} else {
			replies++
		}
	}
	fmt.Printf("\n📊 Statistics:\n")
	fmt.Printf("   • Top-level comments: %d\n", topLevel)
	fmt.Printf("   • Replies: %d\n", replies)
}

func convertToNewFormat(old OldFormat) NewFormat {
	var comments []Comment
	
	// Track which comments should be replies based on conversation flow
	// This is a heuristic approach - you may need to adjust based on your needs
	var lastTopLevelID string
	var lastReplyID string
	commentCounter := 1
	
	for i, item := range old.Conversation {
		for account, text := range item {
			id := fmt.Sprintf("comment_%d", commentCounter)
			commentCounter++
			
			var parent *string
			
			// Heuristic: determine if this should be a reply
			// You can customize this logic based on your conversation patterns
			if i > 0 {
				// Check if this looks like a reply (e.g., starts with certain phrases)
				isReply := false
				replyIndicators := []string{
					"And yet",
					"I was",
					"Spoiler:",
					"Gravity stayed",
					"Five minutes?",
					"Still more",
					"True.",
					"Probably",
					"Shallow,",
					"The toaster",
					"At least",
					"Burn.",
					"Same.",
				}
				
				for _, indicator := range replyIndicators {
					if len(text) >= len(indicator) && text[:len(indicator)] == indicator {
						isReply = true
						break
					}
				}
				
				// If it looks like a reply, attach it to the last comment
				if isReply {
					if lastReplyID != "" {
						parent = &lastReplyID
					} else if lastTopLevelID != "" {
						parent = &lastTopLevelID
					}
					lastReplyID = id
				} else {
					// New top-level comment
					lastTopLevelID = id
					lastReplyID = ""
				}
			} else {
				// First comment is always top-level
				lastTopLevelID = id
			}
			
			comment := Comment{
				ID:      id,
				Parent:  parent,
				Account: account,
				Text:    text,
			}
			
			comments = append(comments, comment)
		}
	}
	
	return NewFormat{Comments: comments}
}

// Alternative: Create a simple linear conversation (all top-level)
// func convertToLinearFormat(old OldFormat) NewFormat {
// 	var comments []Comment
// 	commentCounter := 1
	
// 	for _, item := range old.Conversation {
// 		for account, text := range item {
// 			comment := Comment{
// 				ID:      fmt.Sprintf("comment_%d", commentCounter),
// 				Parent:  nil, // All comments are top-level
// 				Account: account,
// 				Text:    text,
// 			}
// 			commentCounter++
// 			comments = append(comments, comment)
// 		}
// 	}
	
// 	return NewFormat{Comments: comments}
// }