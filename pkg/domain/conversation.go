package domain

import "fmt"

// Conversation represents a structured conversation with comments.
type Conversation struct {
	Comments []*Comment
}

// NewConversation creates a new empty conversation.
func NewConversation() *Conversation {
	return &Conversation{
		Comments: make([]*Comment, 0),
	}
}

// AddComment adds a comment to the conversation.
func (c *Conversation) AddComment(comment *Comment) error {
	if err := comment.Validate(); err != nil {
		return err
	}
	c.Comments = append(c.Comments, comment)
	return nil
}

// Validate validates the entire conversation structure.
func (c *Conversation) Validate() error {
	if len(c.Comments) == 0 {
		return fmt.Errorf("conversation is empty")
	}

	// Check for duplicate IDs
	seen := make(map[string]bool)
	for _, comment := range c.Comments {
		if err := comment.Validate(); err != nil {
			return err
		}
		
		if seen[comment.ID] {
			return fmt.Errorf("duplicate comment ID: %s", comment.ID)
		}
		seen[comment.ID] = true
	}

	// Validate parent references
	for _, comment := range c.Comments {
		if comment.ParentID != nil {
			parentID := *comment.ParentID
			if !seen[parentID] {
				return fmt.Errorf("comment %s: parent '%s' not found", comment.ID, parentID)
			}
			
			// Check parent is top-level (YouTube 2-level limit)
			parent := c.GetCommentByID(parentID)
			if parent == nil {
				return fmt.Errorf("comment %s: parent '%s' not found", comment.ID, parentID)
			}
			if !parent.IsTopLevel() {
				return fmt.Errorf(
					"comment %s: parent '%s' must be top-level (YouTube only allows 2 levels)",
					comment.ID, parentID,
				)
			}
		}
	}

	return nil
}

// GetCommentByID retrieves a comment by its ID.
func (c *Conversation) GetCommentByID(id string) *Comment {
	for _, comment := range c.Comments {
		if comment.ID == id {
			return comment
		}
	}
	return nil
}

// GetTopLevelComments returns all top-level comments.
func (c *Conversation) GetTopLevelComments() []*Comment {
	var topLevel []*Comment
	for _, comment := range c.Comments {
		if comment.IsTopLevel() {
			topLevel = append(topLevel, comment)
		}
	}
	return topLevel
}

// GetReplies returns all replies to a specific comment.
func (c *Conversation) GetReplies(parentID string) []*Comment {
	var replies []*Comment
	for _, comment := range c.Comments {
		if comment.ParentID != nil && *comment.ParentID == parentID {
			replies = append(replies, comment)
		}
	}
	return replies
}

// GetPostOrder returns comments in the correct posting order.
// Top-level comments first, then their replies grouped by parent.
func (c *Conversation) GetPostOrder() []*Comment {
	var order []*Comment
	
	// First pass: all top-level comments
	topLevel := c.GetTopLevelComments()
	order = append(order, topLevel...)
	
	// Second pass: replies grouped by parent
	for _, parent := range topLevel {
		replies := c.GetReplies(parent.ID)
		order = append(order, replies...)
	}
	
	return order
}

// GetCommentsByAccount returns all comments for a specific account.
func (c *Conversation) GetCommentsByAccount(accountID string) []*Comment {
	var accountComments []*Comment
	for _, comment := range c.Comments {
		if comment.AccountID == accountID {
			accountComments = append(accountComments, comment)
		}
	}
	return accountComments
}

// Statistics represents conversation statistics.
type Statistics struct {
	Total          int
	TopLevel       int
	Replies        int
	WithMentions   int
	AccountCounts  map[string]int
	UniqueAccounts int
}

// GetStatistics calculates and returns conversation statistics.
func (c *Conversation) GetStatistics() *Statistics {
	stats := &Statistics{
		Total:         len(c.Comments),
		AccountCounts: make(map[string]int),
	}

	for _, comment := range c.Comments {
		if comment.IsTopLevel() {
			stats.TopLevel++
		} else {
			stats.Replies++
		}
		
		if comment.HasMention() {
			stats.WithMentions++
		}
		
		stats.AccountCounts[comment.AccountID]++
	}
	
	stats.UniqueAccounts = len(stats.AccountCounts)
	
	return stats
}
