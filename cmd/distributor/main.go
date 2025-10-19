package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/alim7007/youtube_project/internal/repository/config"
	"github.com/alim7007/youtube_project/internal/service/distributor"
	"github.com/alim7007/youtube_project/internal/service/youtube"
	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/logger"
)

const (
	appName    = "Multi-Platform Video Distributor"
	appVersion = "2.0.0"
)

func main() {
	// Define CLI flags
	videoPath := flag.String("video", "", "Path to video file (for direct upload mode)")
	title := flag.String("title", "", "Video title")
	description := flag.String("description", "", "Video description")
	tags := flag.String("tags", "", "Comma-separated tags")
	privacy := flag.String("privacy", "public", "Privacy setting (public/private/unlisted)")
	account := flag.String("account", "", "Account email to use")
	platforms := flag.String("platforms", "youtube", "Comma-separated platforms (youtube,tiktok)")
	
	flag.Parse()
	
	// Display banner
	displayBanner()

	// Setup logger
	log := logger.New()
	
	// Check if running in direct upload mode
	if *videoPath != "" {
		log.Info("Running in direct upload mode")
		runDirectUpload(*videoPath, *title, *description, *tags, *privacy, *account, *platforms, log)
		return
	}
	
	// Otherwise run in watch mode
	log.Info("Running in watch mode")
	runWatchMode(log)
}

func runDirectUpload(videoPath, title, description, tags, privacy, account, platformsStr string, log logger.Logger) {
	// Validate required fields
	if title == "" {
		log.Fatal("Title is required", "flag", "-title")
	}
	if description == "" {
		log.Fatal("Description is required", "flag", "-description")
	}
	if account == "" {
		log.Fatal("Account is required", "flag", "-account")
	}
	
	// Load configuration
	configPath := "config.json"
	cfgRepo := config.NewFileRepository()
	cfg, err := cfgRepo.Load(configPath)
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	// Create YouTube service
	ytService, err := youtube.NewService(cfg, log)
	if err != nil {
		log.Fatal("Failed to create YouTube service", "error", err)
	}

	// Create distributor service
	distService, err := distributor.NewService(cfg, ytService, log)
	if err != nil {
		log.Fatal("Failed to create distributor service", "error", err)
	}
	
	// Parse platforms
	platformList := []domain.Platform{}
	for _, p := range strings.Split(platformsStr, ",") {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "youtube" {
			platformList = append(platformList, domain.PlatformYouTube)
		} else if p == "tiktok" {
			platformList = append(platformList, domain.PlatformTikTok)
		}
	}
	
	if len(platformList) == 0 {
		log.Fatal("At least one valid platform required")
	}
	
	// Parse tags
	tagList := []string{}
	if tags != "" {
		for _, tag := range strings.Split(tags, ",") {
			tagList = append(tagList, strings.TrimSpace(tag))
		}
	}
	
	// Create video
	video := &domain.Video{
		FilePath:    videoPath,
		Title:       title,
		Description: description,
		Tags:        tagList,
		Privacy:     domain.VideoPrivacy(privacy),
		AccountID:   account,
	}
	
	// Create job
	job := &domain.DistributionJob{
		Video:     video,
		Platforms: platformList,
		Status:    domain.StatusPending,
	}
	
	// Upload
	ctx := context.Background()
	if err := distService.DistributeVideo(ctx, job); err != nil {
		log.Fatal("Upload failed", "error", err)
	}
	
	if job.HasFailures() {
		log.Error("Upload completed with failures", "summary", job.Summary())
		os.Exit(1)
	} else {
		log.Info("Upload completed successfully", "summary", job.Summary())
	}
}

func runWatchMode(log logger.Logger) {
	log.Info("Starting video distributor")

	// Load configuration
	configPath := "config.json"
	cfgRepo := config.NewFileRepository()
	cfg, err := cfgRepo.Load(configPath)
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	if err := cfgRepo.Validate(cfg); err != nil {
		log.Fatal("Configuration validation failed", "error", err)
	}

	log.Info("Configuration loaded successfully")

	// Validate setup
	if err := validateSetup(cfg); err != nil {
		log.Fatal("Setup validation failed", "error", err)
	}
	log.Info("All credentials validated")

	// Create YouTube service
	ytService, err := youtube.NewService(cfg, log)
	if err != nil {
		log.Fatal("Failed to create YouTube service", "error", err)
	}

	// Create distributor service
	distService, err := distributor.NewService(cfg, ytService, log)
	if err != nil {
		log.Fatal("Failed to create distributor service", "error", err)
	}

	// Display configuration
	displayConfiguration(cfg)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start distributor in a goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := distService.WatchFolder(ctx); err != nil && err != context.Canceled {
			errChan <- err
		}
	}()

	log.Info("Distributor is running. Press Ctrl+C to stop.")

	// Wait for shutdown signal or error
	select {
	case <-sigChan:
		log.Info("Shutdown signal received")
		cancel()
		if err := distService.Stop(ctx); err != nil {
			log.Error("Error during shutdown", "error", err)
		}
		log.Info("Distributor stopped gracefully")

	case err := <-errChan:
		log.Fatal("Distributor error", "error", err)
	}
}

func displayBanner() {
	fmt.Println("═══════════════════════════════════════════════════════════════════")
	fmt.Printf("  %s v%s\n", appName, appVersion)
	fmt.Println("═══════════════════════════════════════════════════════════════════")
	fmt.Println()
}

func displayConfiguration(cfg *config.Config) {
	fmt.Println(strings.Repeat("─", 70))
	fmt.Println("📂 Configuration:")
	fmt.Printf("   • Watch folder: %s\n", cfg.Watcher.Folder)
	fmt.Printf("   • Completed folder: %s\n", cfg.Watcher.CompletedFolder)
	fmt.Printf("   • Check interval: %d seconds\n", cfg.Watcher.CheckIntervalSeconds)
	fmt.Printf("   • Delete after upload: %v\n", cfg.Watcher.DeleteAfterUpload)
	fmt.Printf("   • Move to completed: %v\n", cfg.Watcher.MoveToCompleted)
	fmt.Printf("   • YouTube accounts: %d\n", len(cfg.YouTube.Accounts))
	fmt.Println(strings.Repeat("─", 70))
	fmt.Println()
}

func validateSetup(cfg *config.Config) error {
	// Check YouTube credentials
	if _, err := os.Stat(cfg.YouTube.CredentialsFile); err != nil {
		return fmt.Errorf("YouTube credentials not found: %s", cfg.YouTube.CredentialsFile)
	}

	// Check at least one YouTube account
	if len(cfg.YouTube.Accounts) == 0 {
		return fmt.Errorf("no YouTube accounts configured")
	}

	return nil
}
