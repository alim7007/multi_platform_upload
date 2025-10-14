package tiktok

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Client represents a TikTok API client
type Client struct {
	Token      *Token
	HTTPClient *http.Client
}

// NewClient creates a new TikTok client
func NewClient(tokenPath string) (*Client, error) {
	token, err := LoadToken(tokenPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load token: %w", err)
	}

	return &Client{
		Token:      token,
		HTTPClient: &http.Client{},
	}, nil
}

// GetUserInfo gets basic user information
func (c *Client) GetUserInfo() (*UserInfo, error) {
	// Build URL with required fields parameter
	baseURL := "https://open.tiktokapis.com/v2/user/info/"
	params := url.Values{}
	params.Set("fields", "open_id,union_id,avatar_url,display_name")
	
	reqURL := baseURL + "?" + params.Encode()
	
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.Token.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse response
	var result struct {
		Data struct {
			User UserInfo `json:"user"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			LogID   string `json:"log_id"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w\nBody: %s", err, string(body))
	}

	// TikTok returns "ok" in error.code for success!
	if result.Error.Code != "" && result.Error.Code != "ok" {
		return nil, fmt.Errorf("TikTok error [%s]: %s (LogID: %s)", 
			result.Error.Code, result.Error.Message, result.Error.LogID)
	}

	// Check if user data exists
	if result.Data.User.OpenID == "" {
		return nil, fmt.Errorf("no user data in response: %s", string(body))
	}

	return &result.Data.User, nil
}

// UserInfo represents TikTok user information
type UserInfo struct {
	OpenID      string `json:"open_id"`
	UnionID     string `json:"union_id"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
}