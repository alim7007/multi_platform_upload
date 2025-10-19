package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config represents the application configuration
type Config struct {
	YouTube YouTubeConfig `json:"youtube"`
	TikTok  TikTokConfig  `json:"tiktok"`
	Watcher WatcherConfig `json:"watcher"`
}

// YouTubeConfig holds YouTube-specific configuration
type YouTubeConfig struct {
	CredentialsFile             string          `json:"credentials_file"`
	TokensDirectory             string          `json:"tokens_directory"`
	Accounts                    []AccountConfig `json:"accounts"`
	DelayBetweenCommentsSeconds int             `json:"delay_between_comments_seconds"`
	ConversationFile            string          `json:"conversation_file"` 
}

// TikTokConfig holds TikTok-specific configuration
type TikTokConfig struct {
	Username string `json:"username"` // TikTok username (e.g., "isaac_movieton")
}

// WatcherConfig holds folder watcher configuration
type WatcherConfig struct {
	Folder               string `json:"folder"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
	DeleteAfterUpload    bool   `json:"delete_after_upload"`
	MoveToCompleted      bool   `json:"move_to_completed"`
	CompletedFolder      string `json:"completed_folder"`
}

// AccountConfig represents a single account
type AccountConfig struct {
	Email     string `json:"email"`
	TokenFile string `json:"token_file"`
}

// Load loads configuration from a JSON file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate YouTube config
	if c.YouTube.CredentialsFile == "" {
		return fmt.Errorf("youtube.credentials_file is required")
	}
	if c.YouTube.TokensDirectory == "" {
		return fmt.Errorf("youtube.tokens_directory is required")
	}
	if len(c.YouTube.Accounts) == 0 {
		return fmt.Errorf("youtube.accounts cannot be empty")
	}

	// Validate Watcher config
	if c.Watcher.DeleteAfterUpload && c.Watcher.MoveToCompleted {
		return fmt.Errorf("cannot enable both delete_after_upload and move_to_completed")
	}

	return nil
}