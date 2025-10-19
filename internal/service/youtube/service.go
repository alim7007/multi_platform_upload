package youtube

import (
	"context"
	"fmt"
	"time"

	"github.com/alim7007/youtube_project/internal/adapter/youtube"
	"github.com/alim7007/youtube_project/internal/repository/config"
	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/errors"
	"github.com/alim7007/youtube_project/pkg/logger"
)

// Service implements YouTubeService interface.
type Service struct {
	config  *config.Config
	clients map[string]*youtube.Client
	logger  logger.Logger
	delay   time.Duration
}

// NewService creates a new YouTube service.
func NewService(cfg *config.Config, log logger.Logger) (*Service, error) {
	if log == nil {
		log = logger.New()
	}

	return &Service{
		config:  cfg,
		clients: make(map[string]*youtube.Client),
		logger:  log,
		delay:   time.Duration(cfg.YouTube.DelayBetweenCommentsSeconds) * time.Second,
	}, nil
}

// getOrCreateClient gets or creates a YouTube client for an account.
func (s *Service) getOrCreateClient(ctx context.Context, accountID string) (*youtube.Client, error) {
	// Check if client already exists
	if client, ok := s.clients[accountID]; ok {
		return client, nil
	}

	// Find account config
	var accountConfig *config.AccountEntry
	for _, acc := range s.config.YouTube.Accounts {
		if acc.Email == accountID {
			accountConfig = &acc
			break
		}
	}

	if accountConfig == nil {
		return nil, errors.Wrap(
			errors.ErrNotFound,
			"account_not_found",
			fmt.Sprintf("account %s not found in config", accountID),
		)
	}

	// Create new client
	tokenPath := s.config.YouTube.GetTokenPath(accountConfig.TokenFile)
	client, err := youtube.NewClient(
		s.config.YouTube.CredentialsFile,
		tokenPath,
		accountID,
	)
	if err != nil {
		return nil, errors.Wrap(err, "client_creation_failed", "failed to create YouTube client")
	}

	s.clients[accountID] = client
	return client, nil
}

// PostComment posts a comment on a YouTube video.
func (s *Service) PostComment(ctx context.Context, comment *domain.Comment) (string, error) {
	if err := comment.Validate(); err != nil {
		return "", errors.Wrap(err, "invalid_comment", "comment validation failed")
	}

	client, err := s.getOrCreateClient(ctx, comment.AccountID)
	if err != nil {
		return "", err
	}

	s.logger.Info("Posting comment",
		"comment_id", comment.ID,
		"account", comment.AccountID,
		"is_reply", comment.IsReply(),
	)

	commentID, err := client.PostComment(comment)
	if err != nil {
		s.logger.Error("Failed to post comment",
			"comment_id", comment.ID,
			"account", comment.AccountID,
			"error", err,
		)
		return "", errors.Wrap(err, "comment_post_failed", "failed to post comment")
	}

	s.logger.Info("Comment posted successfully",
		"comment_id", comment.ID,
		"youtube_comment_id", commentID,
	)

	comment.PostedAt = time.Now()
	return commentID, nil
}

// PostConversation posts an entire conversation to a video.
func (s *Service) PostConversation(ctx context.Context, videoID string, conversation *domain.Conversation) error {
	if err := conversation.Validate(); err != nil {
		return errors.Wrap(err, "invalid_conversation", "conversation validation failed")
	}

	stats := conversation.GetStatistics()
	s.logger.Info("Starting conversation posting",
		"video_id", videoID,
		"total_comments", stats.Total,
		"top_level", stats.TopLevel,
		"replies", stats.Replies,
	)

	// Get comments in posting order
	comments := conversation.GetPostOrder()
	postedIDs := make(map[string]string) // map comment ID to YouTube comment ID

	for i, comment := range comments {
		// Set video ID
		comment.VideoID = videoID

		// Print progress to stdout for bot integration
		fmt.Printf("[%d/%d] Posting comment: %s\n", i+1, len(comments), comment.ID)

		// If this is a reply, we need to set the parent YouTube comment ID
		if comment.IsReply() && comment.ParentID != nil {
			youtubeParentID, ok := postedIDs[*comment.ParentID]
			if !ok {
				return fmt.Errorf("parent comment %s not yet posted", *comment.ParentID)
			}
			// Store the YouTube comment ID in a temporary field
			// The adapter will use this to post the reply
			comment.ParentID = &youtubeParentID
		}

		// Post the comment
		youtubeCommentID, err := s.PostComment(ctx, comment)
		if err != nil {
			s.logger.Error("Failed to post comment in conversation",
				"comment_id", comment.ID,
				"position", i+1,
				"total", len(comments),
				"error", err,
			)
			return err
		}

		// Store the YouTube comment ID
		postedIDs[comment.ID] = youtubeCommentID

		// Wait between comments (except for the last one)
		if i < len(comments)-1 {
			s.logger.Debug("Waiting before next comment", "delay", s.delay)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(s.delay):
			}
		}
	}

	s.logger.Info("Conversation posted successfully",
		"video_id", videoID,
		"total_comments", len(comments),
	)

	return nil
}

// UploadVideo uploads a video to YouTube.
func (s *Service) UploadVideo(ctx context.Context, video *domain.Video) (string, error) {
	if err := video.Validate(); err != nil {
		return "", errors.Wrap(err, "invalid_video", "video validation failed")
	}

	client, err := s.getOrCreateClient(ctx, video.AccountID)
	if err != nil {
		return "", err
	}

	s.logger.Info("Uploading video",
		"file", video.FileName(),
		"title", video.Title,
		"account", video.AccountID,
	)

	videoID, err := client.UploadVideo(video)
	if err != nil {
		s.logger.Error("Failed to upload video",
			"file", video.FileName(),
			"account", video.AccountID,
			"error", err,
		)
		return "", errors.Wrap(err, "upload_failed", "failed to upload video")
	}

	s.logger.Info("Video uploaded successfully",
		"video_id", videoID,
		"file", video.FileName(),
	)

	return videoID, nil
}

// GetChannelInfo retrieves channel information for an account.
func (s *Service) GetChannelInfo(ctx context.Context, accountID string) (*domain.Account, error) {
	client, err := s.getOrCreateClient(ctx, accountID)
	if err != nil {
		return nil, err
	}

	channelInfo, err := client.GetChannelInfo()
	if err != nil {
		return nil, errors.Wrap(err, "channel_info_failed", "failed to get channel info")
	}

	account := &domain.Account{
		Email:        accountID,
		ChannelID:    channelInfo.ID,
		ChannelTitle: channelInfo.Title,
		ChannelName:  channelInfo.Handle,
		IsVerified:   true,
	}

	return account, nil
}

// VerifyAccount verifies that an account is properly authenticated.
func (s *Service) VerifyAccount(ctx context.Context, accountID string) error {
	_, err := s.GetChannelInfo(ctx, accountID)
	return err
}
