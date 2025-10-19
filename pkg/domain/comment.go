package domain

import (
	"fmt"
	"time"
)

// Comment represents a YouTube comment in the system.
// It supports both top-level comments and replies with @mentions.
type Comment struct {
	ID        string    // Unique identifier for this comment
	ParentID  *string   // ID of parent comment (nil for top-level)
	AccountID string    // Email/identifier of the account posting
	Text      string    // Comment content
	Mention   *string   // Username to mention (optional)
	PostedAt  time.Time // When the comment was posted (zero if not yet posted)
	VideoID   string    // YouTube video ID
}

// IsTopLevel returns true if this is a top-level comment (not a reply).
func (c *Comment) IsTopLevel() bool {
	return c.ParentID == nil
}

// IsReply returns true if this is a reply to another comment.
func (c *Comment) IsReply() bool {
	return c.ParentID != nil
}

// HasMention returns true if this comment mentions another user.
func (c *Comment) HasMention() bool {
	return c.Mention != nil && *c.Mention != ""
}

// Validate checks if the comment has all required fields.
func (c *Comment) Validate() error {
	if c.ID == "" {
		return ErrInvalidComment("id is required")
	}
	if c.AccountID == "" {
		return ErrInvalidComment("account_id is required")
	}
	if c.Text == "" {
		return ErrInvalidComment("text is required")
	}
	if len(c.Text) > 10000 {
		return ErrInvalidComment("text exceeds maximum length of 10000 characters")
	}
	return nil
}

// FormattedText returns the comment text with @mention if applicable.
func (c *Comment) FormattedText() string {
	if c.HasMention() {
		return fmt.Sprintf("@%s %s", *c.Mention, c.Text)
	}
	return c.Text
}

// ErrInvalidComment creates a validation error for a comment.
func ErrInvalidComment(msg string) error {
	return fmt.Errorf("invalid comment: %s", msg)
}
