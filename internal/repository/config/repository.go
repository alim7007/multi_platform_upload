package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alim7007/youtube_project/pkg/domain"
)

// Config represents the application configuration.
type Config struct {
	YouTube   YouTubeConfig   `json:"youtube"`
	TikTok    TikTokConfig    `json:"tiktok"`
	Instagram InstagramConfig `json:"instagram"`
	Watcher   WatcherConfig   `json:"watcher"`
	Telegram  TelegramConfig  `json:"telegram,omitempty"`
}

// YouTubeConfig holds YouTube-specific configuration.
type YouTubeConfig struct {
	CredentialsFile             string         `json:"credentials_file"`
	TokensDirectory             string         `json:"tokens_directory"`
	Accounts                    []AccountEntry `json:"accounts"`
	DelayBetweenCommentsSeconds int            `json:"delay_between_comments_seconds"`
	ConversationFile            string         `json:"conversation_file"`
}

// AccountEntry represents an account configuration entry.
type AccountEntry struct {
	Email     string `json:"email"`
	TokenFile string `json:"token_file"`
}

// TikTokConfig holds TikTok-specific configuration.
type TikTokConfig struct {
	Username   string `json:"username"`
	CookiesDir string `json:"cookies_dir,omitempty"`
}

// InstagramConfig holds Instagram-specific configuration.
type InstagramConfig struct {
	Username   string `json:"username"`
	SessionDir string `json:"session_dir"`
	APIBaseURL string `json:"api_base_url"`
}

// WatcherConfig holds folder watcher configuration.
type WatcherConfig struct {
	Folder               string `json:"folder"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
	DeleteAfterUpload    bool   `json:"delete_after_upload"`
	MoveToCompleted      bool   `json:"move_to_completed"`
	CompletedFolder      string `json:"completed_folder"`
}

// TelegramConfig holds Telegram bot configuration.
type TelegramConfig struct {
	ConversationsDir string `json:"conversations_dir"`
}

// Repository provides access to configuration.
type Repository interface {
	Load(path string) (*Config, error)
	Save(path string, config *Config) error
	Validate(config *Config) error
}

// FileRepository implements Repository using file system.
type FileRepository struct{}

// NewFileRepository creates a new file-based config repository.
func NewFileRepository() Repository {
	return &FileRepository{}
}

// Load reads configuration from a JSON file.
func (r *FileRepository) Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	r.setDefaults(&cfg)

	return &cfg, nil
}

// Save writes configuration to a JSON file.
func (r *FileRepository) Save(path string, config *Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate checks if the configuration is valid.
func (r *FileRepository) Validate(cfg *Config) error {
	// Validate YouTube config
	if cfg.YouTube.CredentialsFile == "" {
		return fmt.Errorf("youtube.credentials_file is required")
	}
	
	// Check if credentials file exists
	if _, err := os.Stat(cfg.YouTube.CredentialsFile); err != nil {
		return fmt.Errorf("youtube credentials file not found: %s", cfg.YouTube.CredentialsFile)
	}

	if cfg.YouTube.TokensDirectory == "" {
		return fmt.Errorf("youtube.tokens_directory is required")
	}

	if len(cfg.YouTube.Accounts) == 0 {
		return fmt.Errorf("youtube.accounts cannot be empty")
	}

	// Validate each account
	for i, acc := range cfg.YouTube.Accounts {
		if acc.Email == "" {
			return fmt.Errorf("youtube.accounts[%d].email is required", i)
		}
		if acc.TokenFile == "" {
			return fmt.Errorf("youtube.accounts[%d].token_file is required", i)
		}
	}

	// Validate Watcher config
	if cfg.Watcher.Folder == "" {
		cfg.Watcher.Folder = "uploads"
	}
	if cfg.Watcher.CompletedFolder == "" {
		cfg.Watcher.CompletedFolder = "completed"
	}
	if cfg.Watcher.DeleteAfterUpload && cfg.Watcher.MoveToCompleted {
		return fmt.Errorf("cannot enable both delete_after_upload and move_to_completed")
	}

	return nil
}

// setDefaults sets default values for missing configuration.
func (r *FileRepository) setDefaults(cfg *Config) {
	if cfg.YouTube.DelayBetweenCommentsSeconds == 0 {
		cfg.YouTube.DelayBetweenCommentsSeconds = 60
	}
	if cfg.YouTube.ConversationFile == "" {
		cfg.YouTube.ConversationFile = "conversation.json"
	}
	if cfg.Watcher.Folder == "" {
		cfg.Watcher.Folder = "uploads"
	}
	if cfg.Watcher.CompletedFolder == "" {
		cfg.Watcher.CompletedFolder = "completed"
	}
	if cfg.Watcher.CheckIntervalSeconds == 0 {
		cfg.Watcher.CheckIntervalSeconds = 10
	}
	if cfg.Telegram.ConversationsDir == "" {
		cfg.Telegram.ConversationsDir = "bot_conversations"
	}
}

// GetTokenPath returns the full path to a token file.
func (cfg *YouTubeConfig) GetTokenPath(tokenFile string) string {
	return filepath.Join(cfg.TokensDirectory, tokenFile)
}

// ToDomainAccounts converts config accounts to domain accounts.
func (cfg *YouTubeConfig) ToDomainAccounts() []*domain.Account {
	accounts := make([]*domain.Account, len(cfg.Accounts))
	for i, acc := range cfg.Accounts {
		accounts[i] = &domain.Account{
			Email:     acc.Email,
			TokenFile: acc.TokenFile,
		}
	}
	return accounts
}
