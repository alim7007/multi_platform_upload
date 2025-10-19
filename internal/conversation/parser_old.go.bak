package conversation

import (
	"encoding/json"
	"fmt"
	"os"
)

// Comment represents a single comment in the conversation
type Comment struct {
	ID      string  `json:"id"`
	Parent  *string `json:"parent"` // pointer to handle null values properly
	Account string  `json:"account"`
	Text    string  `json:"text"`
	Mention *string `json:"mention"`
}

// Conversation holds all comments
type Conversation struct {
	Comments []Comment `json:"comments"`
}

// Load reads and parses the conversation file
func Load(filename string) (*Conversation, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read conversation file: %w", err)
	}

	var conv Conversation
	if err := json.Unmarshal(data, &conv); err != nil {
		return nil, fmt.Errorf("failed to parse conversation: %w", err)
	}

	return &conv, nil
}

func (c *Conversation) Validate() error {
	if len(c.Comments) == 0 {
		return fmt.Errorf("conversation is empty")
	}

	// Check for duplicate IDs
	seen := make(map[string]bool)
	for _, comment := range c.Comments {
		if comment.ID == "" {
			return fmt.Errorf("comment missing ID")
		}
		if seen[comment.ID] {
			return fmt.Errorf("duplicate comment ID: %s", comment.ID)
		}
		seen[comment.ID] = true

		if comment.Account == "" {
			return fmt.Errorf("comment %s missing account", comment.ID)
		}
		if comment.Text == "" {
			return fmt.Errorf("comment %s missing text", comment.ID)
		}
	}

	// Validate parent references
	for _, comment := range c.Comments {
		if comment.Parent != nil {
			if !seen[*comment.Parent] {
				return fmt.Errorf("comment %s: parent '%s' not found", comment.ID, *comment.Parent)
			}
			// Check parent is top-level (YouTube 2-level limit)
			parent := c.getCommentByID(*comment.Parent)
			if parent.Parent != nil {
				return fmt.Errorf("comment %s: parent '%s' must be a top-level comment (YouTube only allows 2 levels)", 
					comment.ID, *comment.Parent)
			}
		}
	}

	return nil
}

// GetPostOrder returns comments in posting order (top-level first, then their replies)
func (c *Conversation) GetPostOrder() []Comment {
	var order []Comment
	
	// First pass: all top-level comments
	for _, comment := range c.Comments {
		if comment.Parent == nil {
			order = append(order, comment)
		}
	}
	
	// Second pass: all replies (grouped by parent)
	for _, topLevel := range order {
		for _, comment := range c.Comments {
			if comment.Parent != nil && *comment.Parent == topLevel.ID {
				order = append(order, comment)
			}
		}
	}
	
	return order
}

// GetStatistics returns stats about comments
func (c *Conversation) GetStatistics() map[string]int {
	stats := make(map[string]int)
	stats["total"] = len(c.Comments)
	
	topLevel := 0
	replies := 0
	mentions := 0
	
	accountCounts := make(map[string]int)
	
	for _, comment := range c.Comments {
		if comment.Parent == nil {
			topLevel++
		} else {
			replies++
		}
		
		if comment.Mention != nil {
			mentions++
		}
		
		accountCounts[comment.Account]++
	}
	
	stats["top_level"] = topLevel
	stats["replies"] = replies
	stats["with_mentions"] = mentions
	
	for account, count := range accountCounts {
		stats[fmt.Sprintf("account_%s", account)] = count
	}
	
	return stats
}

// getCommentByID finds a comment by ID
func (c *Conversation) getCommentByID(id string) *Comment {
	for i := range c.Comments {
		if c.Comments[i].ID == id {
			return &c.Comments[i]
		}
	}
	return nil
}