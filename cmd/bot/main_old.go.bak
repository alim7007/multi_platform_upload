package main

import (
	"log"
	"os"

	"github.com/alim7007/youtube_project/internal/telegram"
)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("❌ Set TELEGRAM_BOT_TOKEN environment variable\n\n" +
			"Linux/Mac: export TELEGRAM_BOT_TOKEN=\"your_token\"\n" +
			"Windows:   set TELEGRAM_BOT_TOKEN=your_token")
	}

	bot, err := telegram.NewBot(token, "bot_conversations")
	if err != nil {
		log.Fatalf("❌ Failed to create bot: %v", err)
	}

	bot.Start()
}