package domain

import "fmt"

// Account represents a YouTube account in the system.
type Account struct {
	Email         string // Account email (primary identifier)
	TokenFile     string // Path to OAuth token file
	ChannelID     string // YouTube channel ID
	ChannelName   string // Display name or @handle
	ChannelTitle  string // Channel title
	IsVerified    bool   // Whether the account has been verified
	TotalComments int    // Number of comments posted (for stats)
}

// Validate checks if the account has all required fields.
func (a *Account) Validate() error {
	if a.Email == "" {
		return ErrInvalidAccount("email is required")
	}
	if a.TokenFile == "" {
		return ErrInvalidAccount("token_file is required")
	}
	return nil
}

// DisplayName returns the best available display name for the account.
func (a *Account) DisplayName() string {
	if a.ChannelName != "" {
		return a.ChannelName
	}
	if a.ChannelTitle != "" {
		return a.ChannelTitle
	}
	return a.Email
}

// ErrInvalidAccount creates a validation error for an account.
func ErrInvalidAccount(msg string) error {
	return fmt.Errorf("invalid account: %s", msg)
}
