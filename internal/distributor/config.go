package distributor

import (
	"encoding/json"
	"os"
)

// Config holds all configuration
type Config struct {
	YouTube  YouTubeConfig  `json:"youtube"`
	TikTok   TikTokConfig   `json:"tiktok"`
	Instagram InstagramConfig `json:"instagram"`
	Watcher  WatcherConfig  `json:"watcher"`
}

type YouTubeConfig struct {
	CredentialsFile string `json:"credentials_file"`
	TokensDirectory string `json:"tokens_directory"`
	DefaultAccount  string `json:"default_account"`
}

type TikTokConfig struct {
	ClientKey    string `json:"client_key"`
	ClientSecret string `json:"client_secret"`
	AccessToken  string `json:"access_token"`
}

type InstagramConfig struct {
	AccessToken              string `json:"access_token"`
	InstagramBusinessAccountID string `json:"instagram_business_account_id"`
}

type WatcherConfig struct {
	Folder               string `json:"folder"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
	DeleteAfterUpload    bool   `json:"delete_after_upload"`
	MoveToCompleted      bool   `json:"move_to_completed"`
	CompletedFolder      string `json:"completed_folder"`
}

// LoadConfig loads configuration from file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// VideoConfig holds per-video configuration
type VideoConfig struct {
	VideoFile string              `json:"video_file"`
	Metadata  VideoMetadata       `json:"metadata"`
	Platforms PlatformsConfig     `json:"platforms"`
}

type VideoMetadata struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

type PlatformsConfig struct {
	YouTube   *YouTubePlatformConfig   `json:"youtube"`
	TikTok    *TikTokPlatformConfig    `json:"tiktok"`
	Instagram *InstagramPlatformConfig `json:"instagram"`
}

type YouTubePlatformConfig struct {
	Enabled     bool     `json:"enabled"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CategoryID  string   `json:"category_id"`
	Privacy     string   `json:"privacy"`
	Tags        []string `json:"tags"`
}

type TikTokPlatformConfig struct {
	Enabled        bool   `json:"enabled"`
	Caption        string `json:"caption"`
	Privacy        string `json:"privacy"`
	DisableComment bool   `json:"disable_comment"`
	DisableDuet    bool   `json:"disable_duet"`
	DisableStitch  bool   `json:"disable_stitch"`
}

type InstagramPlatformConfig struct {
	Enabled     bool   `json:"enabled"`
	Caption     string `json:"caption"`
	ShareToFeed bool   `json:"share_to_feed"`
}

// LoadVideoConfig loads video configuration
func LoadVideoConfig(path string) (*VideoConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg VideoConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}