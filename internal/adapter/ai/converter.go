package ai

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/errors"
)

// ConvertToConversation converts AI-generated comments to conversation format
// with account assignment and mention logic.
func ConvertToConversation(aiComments *AICommentsData, accounts []string) (*domain.Conversation, error) {
	if aiComments == nil || len(aiComments.Comments) == 0 {
		return nil, errors.New("no_comments", "no comments to convert")
	}

	if len(accounts) == 0 {
		return nil, errors.New("no_accounts", "no accounts provided for comment assignment")
	}

	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	conversation := &domain.Conversation{
		Comments: make([]*domain.Comment, 0, len(aiComments.Comments)),
	}

	// Create a map to store parent comment accounts for mention logic
	parentAccounts := make(map[string]string)

	for i, aiComment := range aiComments.Comments {
		// Assign account in round-robin fashion
		accountIndex := i % len(accounts)
		account := accounts[accountIndex]

		comment := &domain.Comment{
			ID:        aiComment.ID,
			Text:      aiComment.Text,
			AccountID: account,
		}

		// Handle parent and mention logic
		if aiComment.Parent != "" {
			// This is a reply
			comment.ParentID = &aiComment.Parent

			// Get parent's account for potential mention
			if parentAccount, exists := parentAccounts[aiComment.Parent]; exists {
				// 50% chance to mention the parent commenter
				if rand.Float32() < 0.5 {
					comment.Mention = &parentAccount
				}
			}
		} else {
			// This is a top-level comment (parent is null)
			comment.ParentID = nil
			// Store this comment's account for future replies
			parentAccounts[aiComment.ID] = account
		}

		conversation.Comments = append(conversation.Comments, comment)
	}

	return conversation, nil
}

// ConvertToJSON converts AI-generated comments to JSON format string.
func ConvertToJSON(aiComments *AICommentsData, accounts []string) (string, error) {
	conversation, err := ConvertToConversation(aiComments, accounts)
	if err != nil {
		return "", err
	}

	jsonData, err := json.MarshalIndent(conversation, "", "  ")
	if err != nil {
		return "", errors.Wrap(err, "json_marshal_failed", "failed to marshal conversation to JSON")
	}

	return string(jsonData), nil
}

// ParseCommentCount extracts the comment count from user input.
// Supports patterns like: "3 comments", "generate 5", "need 10", etc.
func ParseCommentCount(input string) int {
	input = strings.ToLower(input)
	
	// Try to find patterns with numbers
	patterns := []string{
		"comments",
		"generate",
		"make",
		"create",
		"need",
	}

	for _, pattern := range patterns {
		if idx := strings.Index(input, pattern); idx != -1 {
			// Look for a number before or after the keyword
			words := strings.Fields(input)
			for i, word := range words {
				// Check if this word contains the pattern
				if strings.Contains(word, pattern) {
					// Check previous and next words for numbers
					if i > 0 {
						var count int
						if _, err := fmt.Sscanf(words[i-1], "%d", &count); err == nil && count > 0 {
							return count
						}
					}
					if i < len(words)-1 {
						var count int
						if _, err := fmt.Sscanf(words[i+1], "%d", &count); err == nil && count > 0 {
							return count
						}
					}
				}
			}
		}
	}

	// Default to 4 comments if no count found
	return 4
}
