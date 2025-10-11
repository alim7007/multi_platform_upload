package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config represents the application configuration
type Config struct {
	Accounts                    []Account `json:"accounts"`
	DelayBetweenCommentsSeconds int       `json:"delay_between_comments_seconds"`
	CredentialsFile             string    `json:"credentials_file"`
	ConversationFile            string    `json:"conversation_file"`
	TokensDirectory             string    `json:"tokens_directory"`
}

// Account represents a YouTube account configuration
type Account struct {
	Email     string `json:"email"`
	TokenFile string `json:"token_file"`
}

// Load reads and parses the configuration file
func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if cfg.TokensDirectory == "" {
		cfg.TokensDirectory = "tokens"
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.Accounts) == 0 {
		return fmt.Errorf("no accounts configured")
	}

	if c.CredentialsFile == "" {
		return fmt.Errorf("credentials file not specified")
	}

	if c.ConversationFile == "" {
		return fmt.Errorf("conversation file not specified")
	}

	return nil
}