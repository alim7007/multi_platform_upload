package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/alim7007/youtube_project/internal/repository/config"
	"github.com/alim7007/youtube_project/internal/repository/conversation"
	"github.com/alim7007/youtube_project/internal/service/youtube"
	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/logger"
)

const (
	appName    = "YouTube Comment Poster"
	appVersion = "2.0.0"
)

type options struct {
	configPath       string
	conversationPath string
	videoID          string
	logLevel         string
}

func main() {
	// Parse command-line flags
	opts := parseFlags()

	// Setup logger
	log := setupLogger(opts.logLevel)

	// Display banner
	displayBanner(log)

	// Load configuration
	log.Info("Loading configuration", "path", opts.configPath)
	cfgRepo := config.NewFileRepository()
	cfg, err := cfgRepo.Load(opts.configPath)
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	if err := cfgRepo.Validate(cfg); err != nil {
		log.Fatal("Configuration validation failed", "error", err)
	}
	log.Info("Configuration loaded successfully")

	// Load conversation
	log.Info("Loading conversation", "path", opts.conversationPath)
	convRepo := conversation.NewFileRepository()
	conv, err := convRepo.Load(opts.conversationPath)
	if err != nil {
		log.Fatal("Failed to load conversation", "error", err)
	}
	log.Info("Conversation loaded successfully")

	// Display statistics
	displayStatistics(log, conv, cfg)

	// Create YouTube service
	log.Info("Initializing YouTube service")
	svc, err := youtube.NewService(cfg, log)
	if err != nil {
		log.Fatal("Failed to create YouTube service", "error", err)
	}

	// Verify all accounts
	log.Info("Verifying accounts")
	ctx := context.Background()
	for _, acc := range cfg.YouTube.Accounts {
		if err := svc.VerifyAccount(ctx, acc.Email); err != nil {
			log.Fatal("Account verification failed", "account", acc.Email, "error", err)
		}
		log.Info("Account verified", "account", acc.Email)
	}

	// Post conversation
	log.Info("Starting conversation posting", "video_id", opts.videoID)
	fmt.Println(strings.Repeat("─", 70))
	
	if err := svc.PostConversation(ctx, opts.videoID, conv); err != nil {
		log.Fatal("Failed to post conversation", "error", err)
	}

	log.Info("✅ All comments posted successfully!")
	log.Info("🎬 Video: https://youtube.com/watch?v=%s", opts.videoID)
}

func parseFlags() *options {
	opts := &options{}

	flag.StringVar(&opts.configPath, "config", "config.json", "Path to config.json")
	flag.StringVar(&opts.conversationPath, "conversation", "conversation.json", "Path to conversation.json")
	flag.StringVar(&opts.logLevel, "log-level", "info", "Log level (debug, info, warn, error)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s v%s\n\n", appName, appVersion)
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <VIDEO_ID>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s dQw4w9WgXcQ\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -conversation custom.json dQw4w9WgXcQ\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -log-level debug dQw4w9WgXcQ\n", os.Args[0])
	}

	flag.Parse()

	// Get video ID
	if len(flag.Args()) < 1 {
		flag.Usage()
		os.Exit(1)
	}
	opts.videoID = flag.Args()[0]

	return opts
}

func setupLogger(level string) logger.Logger {
	var logLevel logger.Level
	switch strings.ToLower(level) {
	case "debug":
		logLevel = logger.LevelDebug
	case "info":
		logLevel = logger.LevelInfo
	case "warn":
		logLevel = logger.LevelWarn
	case "error":
		logLevel = logger.LevelError
	default:
		logLevel = logger.LevelInfo
	}
	return logger.NewWithLevel(logLevel)
}

func displayBanner(log logger.Logger) {
	fmt.Println(strings.Repeat("═", 70))
	fmt.Printf("  %s v%s\n", appName, appVersion)
	fmt.Println(strings.Repeat("═", 70))
	fmt.Println()
}

func displayStatistics(log logger.Logger, conv *domain.Conversation, cfg *config.Config) {
	stats := conv.GetStatistics()

	fmt.Println(strings.Repeat("─", 70))
	fmt.Println("📊 Comment Statistics:")
	fmt.Printf("   • Total comments: %d\n", stats.Total)
	fmt.Printf("   • Top-level: %d | Replies: %d\n", stats.TopLevel, stats.Replies)
	fmt.Printf("   • With @mentions: %d\n", stats.WithMentions)
	fmt.Printf("   • Unique accounts: %d\n", stats.UniqueAccounts)
	fmt.Printf("   • Delay between comments: %d seconds\n", cfg.YouTube.DelayBetweenCommentsSeconds)

	fmt.Println("\n👥 Comments per account:")
	for account, count := range stats.AccountCounts {
		fmt.Printf("   • %s: %d comments\n", account, count)
	}
	fmt.Println(strings.Repeat("─", 70))
	fmt.Println()
}
