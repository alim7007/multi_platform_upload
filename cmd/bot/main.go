package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/alim7007/youtube_project/internal/repository/conversation"
	"github.com/alim7007/youtube_project/internal/service/telegram"
	"github.com/alim7007/youtube_project/pkg/logger"
)

const (
	appName    = "YouTube Comment Telegram Bot"
	appVersion = "2.0.0"
)

func main() {
	// Display banner
	displayBanner()

	// Get Telegram bot token from environment
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		fmt.Println("❌ Error: TELEGRAM_BOT_TOKEN environment variable not set")
		fmt.Println("\nSet it with:")
		fmt.Println("  Linux/Mac: export TELEGRAM_BOT_TOKEN=\"your_token\"")
		fmt.Println("  Windows:   set TELEGRAM_BOT_TOKEN=your_token")
		os.Exit(1)
	}

	// Setup logger
	log := logger.New()
	log.Info("Starting Telegram bot")

	// Create conversation repository
	convRepo := conversation.NewFileRepository()

	// Create Telegram service
	conversationsDir := "bot_conversations"
	svc, err := telegram.NewService(token, conversationsDir, convRepo, log)
	if err != nil {
		log.Fatal("Failed to create Telegram service", "error", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start bot in a goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := svc.Start(ctx); err != nil && err != context.Canceled {
			errChan <- err
		}
	}()

	log.Info("Bot is running. Press Ctrl+C to stop.")

	// Wait for shutdown signal or error
	select {
	case <-sigChan:
		log.Info("Shutdown signal received")
		cancel()
		if err := svc.Stop(ctx); err != nil {
			log.Error("Error during shutdown", "error", err)
		}
		log.Info("Bot stopped gracefully")

	case err := <-errChan:
		log.Fatal("Bot error", "error", err)
	}
}

func displayBanner() {
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("  %s v%s\n", appName, appVersion)
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
}
