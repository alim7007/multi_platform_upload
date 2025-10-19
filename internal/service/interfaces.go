package service

import (
	"context"

	"github.com/alim7007/youtube_project/pkg/domain"
)

// YouTubeService defines the interface for YouTube operations.
type YouTubeService interface {
	// PostComment posts a comment on a YouTube video.
	PostComment(ctx context.Context, comment *domain.Comment) (string, error)
	
	// PostConversation posts an entire conversation to a video.
	PostConversation(ctx context.Context, videoID string, conversation *domain.Conversation) error
	
	// UploadVideo uploads a video to YouTube.
	UploadVideo(ctx context.Context, video *domain.Video) (string, error)
	
	// GetChannelInfo retrieves channel information for an account.
	GetChannelInfo(ctx context.Context, accountID string) (*domain.Account, error)
	
	// VerifyAccount verifies that an account is properly authenticated.
	VerifyAccount(ctx context.Context, accountID string) error
}

// TelegramService defines the interface for Telegram bot operations.
type TelegramService interface {
	// Start starts the Telegram bot.
	Start(ctx context.Context) error
	
	// Stop gracefully stops the Telegram bot.
	Stop(ctx context.Context) error
	
	// SendMessage sends a message to a chat.
	SendMessage(ctx context.Context, chatID int64, message string) error
}

// DistributorService defines the interface for multi-platform video distribution.
type DistributorService interface {
	// DistributeVideo distributes a video to multiple platforms.
	DistributeVideo(ctx context.Context, job *domain.DistributionJob) error
	
	// WatchFolder watches a folder for new videos and distributes them.
	WatchFolder(ctx context.Context) error
	
	// Stop gracefully stops the distributor.
	Stop(ctx context.Context) error
}

// AuthService defines the interface for authentication operations.
type AuthService interface {
	// Authenticate performs OAuth authentication for a YouTube account.
	Authenticate(ctx context.Context, accountID string) error
	
	// RefreshToken refreshes an expired OAuth token.
	RefreshToken(ctx context.Context, accountID string) error
	
	// ValidateToken checks if a token is valid.
	ValidateToken(ctx context.Context, accountID string) (bool, error)
}
