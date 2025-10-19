package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/youtube/v3"
)

// Client wraps the YouTube API service
type Client struct {
	Service *youtube.Service
	Account string
}

// NewClient creates a new authenticated YouTube client
func NewClient(credentialsFile, tokenFile, account string) (*Client, error) {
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
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var token oauth2.Token
	if err := json.Unmarshal(tokenData, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Create HTTP client
	httpClient := config.Client(context.Background(), &token)

	// Create YouTube service
	service, err := youtube.New(httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		Service: service,
		Account: account,
	}, nil
}

// GetChannelInfo retrieves information about the authenticated channel
func (c *Client) GetChannelInfo() (*youtube.Channel, error) {
	call := c.Service.Channels.List([]string{"snippet"}).Mine(true)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get channel info: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("no channel found for this account")
	}

	return response.Items[0], nil
}

// GetChannelName retrieves the display name/handle for the authenticated channel
func (c *Client) GetChannelName() (string, error) {
	call := c.Service.Channels.List([]string{"snippet"}).Mine(true)
	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("failed to get channel info: %w", err)
	}

	if len(response.Items) == 0 {
		return "", fmt.Errorf("no channel found for this account")
	}

	channel := response.Items[0]
	
	// Try to get custom URL (like @username)
	if channel.Snippet.CustomUrl != "" {
		// CustomUrl already includes @ or doesn't, so normalize it
		customUrl := channel.Snippet.CustomUrl
		if !strings.HasPrefix(customUrl, "@") {
			customUrl = "@" + customUrl
		}
		return customUrl, nil
	}

	// Fallback to channel title
	return "@" + channel.Snippet.Title, nil
}