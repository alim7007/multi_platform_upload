package config

import (
	"encoding/json"
	"os"

	"github.com/alim7007/youtube_project/pkg/errors"
)

// Config represents the application configuration.
type Config struct {
	YouTube YouTubeConfig `json:"youtube"`
	TikTok  TikTokConfig  `json:"tiktok"`
	Instagram InstagramConfig `json:"instagram"`
	Watcher WatcherConfig `json:"watcher"`
}

// YouTubeConfig represents YouTube-specific configuration.
type YouTubeConfig struct {
	CredentialsFile           string    `json:"credentials_file"`
	TokensDirectory           string    `json:"tokens_directory"`
	DefaultAccount            string    `json:"default_account"`
	Accounts                  []Account `json:"accounts"`
	DelayBetweenCommentsSeconds int    `json:"delay_between_comments_seconds"`
	ConversationFile          string    `json:"conversation_file"`
	DefaultPrivacy            string    `json:"default_privacy"`
}

// Account represents a YouTube account configuration.
type Account struct {
	Email     string `json:"email"`
	TokenFile string `json:"token_file"`
}

// TikTokConfig represents TikTok-specific configuration.
type TikTokConfig struct {
	Username       string `json:"username"`
	DefaultPrivacy string `json:"default_privacy"`
}

// InstagramConfig represents Instagram-specific configuration.
type InstagramConfig struct {
	Username   string `json:"username"`
	SessionDir string `json:"session_dir"`
	APIBaseURL string `json:"api_base_url"`
}

// WatcherConfig represents watcher-specific configuration.
type WatcherConfig struct {
	Folder               string `json:"folder"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
	DeleteAfterUpload    bool   `json:"delete_after_upload"`
	MoveToCompleted      bool   `json:"move_to_completed"`
	CompletedFolder      string `json:"completed_folder"`
}

var cachedConfig *Config

// Load loads the configuration from the specified file.
func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.Wrap(err, "config_read_failed", "failed to read config file")
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, errors.Wrap(err, "config_parse_failed", "failed to parse config file")
	}

	cachedConfig = &cfg
	return &cfg, nil
}

// LoadDefault loads the default configuration from config.json.
func LoadDefault() (*Config, error) {
	if cachedConfig != nil {
		return cachedConfig, nil
	}
	return Load("config.json")
}

// GetAccounts returns all YouTube account emails.
func GetAccounts() ([]string, error) {
	cfg, err := LoadDefault()
	if err != nil {
		return nil, err
	}

	emails := make([]string, 0, len(cfg.YouTube.Accounts))
	for _, account := range cfg.YouTube.Accounts {
		emails = append(emails, account.Email)
	}

	if len(emails) == 0 {
		return nil, errors.New("no_accounts", "no YouTube accounts configured")
	}

	return emails, nil
}

// GetDefaultAccount returns the default YouTube account email.
func GetDefaultAccount() (string, error) {
	cfg, err := LoadDefault()
	if err != nil {
		return "", err
	}

	if cfg.YouTube.DefaultAccount == "" {
		return "", errors.New("no_default_account", "no default account configured")
	}

	return cfg.YouTube.DefaultAccount, nil
}
