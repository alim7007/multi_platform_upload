package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/alim7007/youtube_project/internal/repository/config"
	"github.com/alim7007/youtube_project/internal/service/distributor"
	"github.com/alim7007/youtube_project/internal/service/youtube"
	"github.com/alim7007/youtube_project/pkg/logger"
)

const (
	appName    = "Multi-Platform Video Distributor"
	appVersion = "2.0.0"
)

func main() {
	// Display banner
	displayBanner()

	// Setup logger
	log := logger.New()
	log.Info("Starting video distributor in watch mode")
	
	// Run watch mode (production mode)
	runWatchMode(log)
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
