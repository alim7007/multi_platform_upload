package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/alim7007/youtube_project/pkg/domain"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Client wraps the YouTube API service for interacting with YouTube.
type Client struct {
	service   *youtube.Service
	accountID string
}

// NewClient creates a new authenticated YouTube client.
func NewClient(credentialsFile, tokenFile, accountID string) (*Client, error) {
	// Read credentials
	credData, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials: %w", err)
	}

	config, err := google.ConfigFromJSON(credData, youtube.YoutubeForceSslScope)
	if err != nil {
		return nil, fmt.Errorf("failed to parse credentials: %w", err)
	}

	// Read token
	tokenData, err := os.ReadFile(tokenFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read token file %s: %w", tokenFile, err)
	}

	var token oauth2.Token
	if err := json.Unmarshal(tokenData, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Create HTTP client
	ctx := context.Background()
	httpClient := config.Client(ctx, &token)

	// Create YouTube service
	service, err := youtube.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		service:   service,
		accountID: accountID,
	}, nil
}

// ChannelInfo represents YouTube channel information.
type ChannelInfo struct {
	ID     string
	Title  string
	Handle string
}

// GetChannelInfo retrieves information about the authenticated channel.
func (c *Client) GetChannelInfo() (*ChannelInfo, error) {
	call := c.service.Channels.List([]string{"snippet"}).Mine(true)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get channel info: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("no channel found for this account")
	}

	channel := response.Items[0]
	
	// Get channel handle/custom URL
	handle := ""
	if channel.Snippet.CustomUrl != "" {
		handle = channel.Snippet.CustomUrl
		if handle[0] != '@' {
			handle = "@" + handle
		}
	}

	return &ChannelInfo{
		ID:     channel.Id,
		Title:  channel.Snippet.Title,
		Handle: handle,
	}, nil
}

// PostComment posts a comment on a YouTube video.
func (c *Client) PostComment(comment *domain.Comment) (string, error) {
	// Top-level comments and replies use different API endpoints
	if comment.IsReply() && comment.ParentID != nil {
		// For replies, use Comments.Insert
		snippet := &youtube.CommentSnippet{
			ParentId:     *comment.ParentID,
			TextOriginal: comment.FormattedText(),
		}

		youtubeComment := &youtube.Comment{
			Snippet: snippet,
		}

		call := c.service.Comments.Insert([]string{"snippet"}, youtubeComment)
		response, err := call.Do()
		if err != nil {
			return "", fmt.Errorf("failed to post reply: %w", err)
		}

		return response.Id, nil
	} else {
		// For top-level comments, use CommentThreads.Insert
		snippet := &youtube.CommentSnippet{
			TextOriginal: comment.FormattedText(),
		}

		topLevelComment := &youtube.Comment{
			Snippet: snippet,
		}

		commentThread := &youtube.CommentThread{
			Snippet: &youtube.CommentThreadSnippet{
				VideoId:         comment.VideoID,
				TopLevelComment: topLevelComment,
			},
		}

		call := c.service.CommentThreads.Insert([]string{"snippet"}, commentThread)
		response, err := call.Do()
		if err != nil {
			return "", fmt.Errorf("failed to post top-level comment: %w", err)
		}

		// Return the actual comment ID, not the thread ID
		return response.Snippet.TopLevelComment.Id, nil
	}
}

// UploadVideo uploads a video to YouTube.
func (c *Client) UploadVideo(video *domain.Video) (string, error) {
	// Open video file
	file, err := os.Open(video.FilePath)
	if err != nil {
		return "", fmt.Errorf("failed to open video file: %w", err)
	}
	defer file.Close()

	// Create video resource
	youtubeVideo := &youtube.Video{
		Snippet: &youtube.VideoSnippet{
			Title:       video.Title,
			Description: video.Description,
			Tags:        video.Tags,
			CategoryId:  video.CategoryID,
		},
		Status: &youtube.VideoStatus{
			PrivacyStatus: string(video.Privacy),
		},
	}

	// Upload video
	call := c.service.Videos.Insert([]string{"snippet", "status"}, youtubeVideo)
	call = call.Media(file)

	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("failed to upload video: %w", err)
	}

	return response.Id, nil
}
