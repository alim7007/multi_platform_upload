package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/alim7007/youtube_project/internal/conversation"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type BotSession struct {
	State            string // "idle", "awaiting_video_id"
	ConversationJSON string
	VideoID          string
}

var sessions = make(map[int64]*BotSession)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("❌ TELEGRAM_BOT_TOKEN environment variable not set\n\n" +
			"Please set it:\n" +
			"  Linux/Mac: export TELEGRAM_BOT_TOKEN=\"your_token\"\n" +
			"  Windows:   set TELEGRAM_BOT_TOKEN=your_token")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("❌ Failed to create bot: %v\n\nMake sure your token is correct!", err)
	}

	bot.Debug = false
	log.Printf("✅ Bot started successfully!")
	log.Printf("📱 Bot username: @%s", bot.Self.UserName)
	log.Printf("🔗 Bot link: https://t.me/%s", bot.Self.UserName)
	log.Printf("⏳ Waiting for messages...")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		
		// Initialize session if not exists
		if sessions[chatID] == nil {
			sessions[chatID] = &BotSession{State: "idle"}
		}

		handleMessage(bot, update.Message, sessions[chatID])
	}
}

func handleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message, session *BotSession) {
	chatID := message.Chat.ID

	// Handle commands
	if message.IsCommand() {
		switch message.Command() {
		case "start":
			msg := tgbotapi.NewMessage(chatID, 
				"🤖 *YouTube Comment Bot*\n\n"+
				"How to use:\n"+
				"1️⃣ Send me conversation JSON (paste directly)\n"+
				"2️⃣ I'll validate it and ask for video ID\n"+
				"3️⃣ Send video ID or URL\n"+
				"4️⃣ I'll post comments automatically!\n\n"+
				"Commands:\n"+
				"/start - Show this message\n"+
				"/cancel - Cancel current operation\n"+
				"/status - Show current status\n\n"+
				"📝 Just paste your JSON to begin!")
			msg.ParseMode = "Markdown"
			bot.Send(msg)
			session.State = "idle"
			return

		case "cancel":
			session.State = "idle"
			session.ConversationJSON = ""
			session.VideoID = ""
			msg := tgbotapi.NewMessage(chatID, "❌ Operation cancelled. Send JSON to start again.")
			bot.Send(msg)
			return

		case "status":
			var statusMsg string
			switch session.State {
			case "idle":
				statusMsg = "📊 Status: Idle\n\n💡 Send me JSON to start!"
			case "awaiting_video_id":
				statusMsg = "📊 Status: Waiting for video ID\n\n🎬 Send me a YouTube video ID or URL"
			default:
				statusMsg = fmt.Sprintf("📊 Status: %s", session.State)
			}
			msg := tgbotapi.NewMessage(chatID, statusMsg)
			bot.Send(msg)
			return
		}
	}

	// Handle state-based input
	switch session.State {
	case "awaiting_video_id":
		handleVideoID(bot, message, session)
		
	case "idle":
		// Try to parse as JSON
		handleJSON(bot, message, session)

	default:
		msg := tgbotapi.NewMessage(chatID, 
			"ℹ️ Send me JSON to start, or /start for help.")
		bot.Send(msg)
	}
}

func handleJSON(bot *tgbotapi.BotAPI, message *tgbotapi.Message, session *BotSession) {
	chatID := message.Chat.ID
	jsonText := message.Text

	// Check if it looks like JSON
	jsonText = strings.TrimSpace(jsonText)
	if !strings.HasPrefix(jsonText, "{") {
		msg := tgbotapi.NewMessage(chatID, 
			"ℹ️ This doesn't look like JSON.\n\n"+
			"Send me conversation JSON like:\n"+
			"```json\n"+
			"{\n"+
			"  \"comments\": [\n"+
			"    {\n"+
			"      \"id\": \"c1\",\n"+
			"      \"parent\": null,\n"+
			"      \"account\": \"email@gmail.com\",\n"+
			"      \"text\": \"Comment text\",\n"+
			"      \"mention\": null\n"+
			"    }\n"+
			"  ]\n"+
			"}\n"+
			"```")
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	// Show processing message
	processingMsg := tgbotapi.NewMessage(chatID, "⏳ Validating JSON...")
	bot.Send(processingMsg)

	// Try to parse and validate JSON
	var conv conversation.Conversation
	if err := json.Unmarshal([]byte(jsonText), &conv); err != nil {
		msg := tgbotapi.NewMessage(chatID, 
			fmt.Sprintf("❌ Invalid JSON format:\n```\n%v\n```\n\nPlease fix and resend.", err))
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	// Validate conversation structure
	if err := conv.Validate(); err != nil {
		msg := tgbotapi.NewMessage(chatID, 
			fmt.Sprintf("❌ Validation failed:\n```\n%v\n```\n\nPlease fix and resend.", err))
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	// JSON is valid - save it
	session.ConversationJSON = jsonText
	session.State = "awaiting_video_id"

	// Save to conversation.json immediately
	if err := os.WriteFile("conversation.json", []byte(jsonText), 0644); err != nil {
		msg := tgbotapi.NewMessage(chatID, 
			fmt.Sprintf("❌ Failed to save conversation.json:\n%v", err))
		bot.Send(msg)
		session.State = "idle"
		return
	}

	stats := conv.GetStatistics()
	statsMsg := fmt.Sprintf(
		"✅ JSON validated and saved!\n\n"+
		"📊 Statistics:\n"+
		"• Total comments: %d\n"+
		"• Top-level: %d\n"+
		"• Replies: %d\n"+
		"• With mentions: %d\n\n"+
		"💾 conversation.json updated!\n\n"+
		"🎬 Now send me the YouTube Video ID or URL.\n\n"+
		"Examples:\n"+
		"• `dQw4w9WgXcQ`\n"+
		"• `https://youtube.com/watch?v=dQw4w9WgXcQ`\n"+
		"• `https://youtu.be/dQw4w9WgXcQ`\n"+
		"• `https://youtube.com/shorts/dQw4w9WgXcQ`",
		stats["total"],
		stats["top_level"],
		stats["replies"],
		stats["with_mentions"])

	msg := tgbotapi.NewMessage(chatID, statsMsg)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}

func handleVideoID(bot *tgbotapi.BotAPI, message *tgbotapi.Message, session *BotSession) {
	chatID := message.Chat.ID
	input := strings.TrimSpace(message.Text)

	// Extract video ID from URL or use as-is
	videoID := extractVideoID(input)
	if videoID == "" {
		msg := tgbotapi.NewMessage(chatID, 
			"❌ Invalid video ID or URL.\n\n"+
			"Send either:\n"+
			"• Video ID: `dQw4w9WgXcQ`\n"+
			"• URL: `https://youtube.com/watch?v=dQw4w9WgXcQ`\n"+
			"• Short URL: `https://youtu.be/dQw4w9WgXcQ`\n"+
			"• Shorts URL: `https://youtube.com/shorts/dQw4w9WgXcQ`")
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	session.VideoID = videoID

	msg := tgbotapi.NewMessage(chatID, 
		fmt.Sprintf("✅ Video ID: `%s`\n\n🚀 Starting to post comments...\n\nThis may take a few minutes...", videoID))
	msg.ParseMode = "Markdown"
	bot.Send(msg)

	// Run poster
	go runPoster(bot, chatID, videoID, session)
}

func extractVideoID(input string) string {
	// If it's already a video ID (11 characters, alphanumeric with - and _)
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{11}$`, input); matched {
		return input
	}

	// Extract from various YouTube URL formats
	patterns := []string{
		`(?:youtube\.com/watch\?v=|youtu\.be/)([a-zA-Z0-9_-]{11})`,
		`youtube\.com/shorts/([a-zA-Z0-9_-]{11})`,
		`youtube\.com/embed/([a-zA-Z0-9_-]{11})`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(input)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}

func runPoster(bot *tgbotapi.BotAPI, chatID int64, videoID string, session *BotSession) {
	cmd := exec.Command("go", "run", "cmd/poster/main.go", videoID)
	cmd.Dir = "."

	output, err := cmd.CombinedOutput()
	
	session.State = "idle"
	session.ConversationJSON = ""
	session.VideoID = ""

	if err != nil {
		errorMsg := fmt.Sprintf("❌ Posting failed:\n```\n%s\n```", string(output))
		msg := tgbotapi.NewMessage(chatID, errorMsg)
		msg.ParseMode = "Markdown"
		bot.Send(msg)
		return
	}

	// Success - send output
	successMsg := fmt.Sprintf(
		"✅ Comments posted successfully!\n\n"+
		"📺 Video: https://youtube.com/watch?v=%s\n\n"+
		"Output:\n```\n%s\n```\n\n"+
		"Send new JSON to post more comments!",
		videoID,
		limitOutput(string(output), 3000))
	
	msg := tgbotapi.NewMessage(chatID, successMsg)
	msg.ParseMode = "Markdown"
	bot.Send(msg)
}

func limitOutput(output string, maxLen int) string {
	if len(output) <= maxLen {
		return output
	}
	return output[:maxLen] + "\n... (output truncated)"
}