package telegram

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alim7007/youtube_project/internal/conversation"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot represents the Telegram bot
type Bot struct {
	API        *tgbotapi.BotAPI
	Sessions   map[int64]*Session
	sessionsMu sync.RWMutex
	ConvDir    string
}

// Session represents a user's conversation state
type Session struct {
	State string // "idle" or "awaiting_video"
	mu    sync.RWMutex
}

// NewBot creates a new bot instance
func NewBot(token string, conversationsDir string) (*Bot, error) {
	botAPI, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(conversationsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create conversations directory: %w", err)
	}

	return &Bot{
		API:      botAPI,
		Sessions: make(map[int64]*Session),
		ConvDir:  conversationsDir,
	}, nil
}

// Start starts the bot
func (b *Bot) Start() {
	log.Printf("✅ Bot started!")
	log.Printf("📱 Bot: @%s", b.API.Self.UserName)
	log.Printf("💾 Conversations: %s", b.ConvDir)
	log.Printf("⏳ Waiting for messages...\n")

	updates := b.API.GetUpdatesChan(tgbotapi.NewUpdate(0))

	for update := range updates {
		if update.Message == nil {
			continue
		}

		go b.handleMessage(update.Message)
	}
}

// handleMessage handles incoming messages
func (b *Bot) handleMessage(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	text := message.Text

	session := b.getOrCreateSession(chatID)

	session.mu.Lock()
	defer session.mu.Unlock()

	if message.IsCommand() {
		b.handleCommand(chatID, message.Command(), session)
		return
	}

	switch session.State {
	case "idle":
		b.handleJSON(chatID, text, session)
	case "awaiting_video":
		b.handleVideoID(chatID, text, session)
	}
}

// getOrCreateSession gets or creates a session
func (b *Bot) getOrCreateSession(chatID int64) *Session {
	b.sessionsMu.Lock()
	defer b.sessionsMu.Unlock()

	if b.Sessions[chatID] == nil {
		b.Sessions[chatID] = &Session{State: "idle"}
	}
	return b.Sessions[chatID]
}

// handleCommand handles bot commands
func (b *Bot) handleCommand(chatID int64, command string, session *Session) {
	switch command {
	case "start":
		msg := tgbotapi.NewMessage(chatID,
			"🤖 *YouTube Comment Bot*\n\n"+
				"How to use:\n"+
				"1️⃣ Send me conversation JSON\n"+
				"2️⃣ Send video ID or URL\n"+
				"3️⃣ I'll post comments!\n\n"+
				"Commands:\n"+
				"/start - Show this message\n"+
				"/cancel - Cancel operation\n\n"+
				"📝 Paste your JSON to begin!")
		msg.ParseMode = "Markdown"
		b.API.Send(msg)
		session.State = "idle"

	case "cancel":
		session.State = "idle"
		b.API.Send(tgbotapi.NewMessage(chatID, "❌ Cancelled. Send JSON to start."))
	}
}

// handleJSON handles JSON input
func (b *Bot) handleJSON(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)

	if !strings.HasPrefix(text, "{") {
		msg := tgbotapi.NewMessage(chatID, "❌ This doesn't look like JSON. Send conversation JSON:")
		b.API.Send(msg)
		return
	}

	// Validate JSON
	var conv conversation.Conversation
	if err := json.Unmarshal([]byte(text), &conv); err != nil {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Invalid JSON:\n```\n%v\n```", err))
		msg.ParseMode = "Markdown"
		b.API.Send(msg)
		return
	}

	if err := conv.Validate(); err != nil {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Validation failed:\n```\n%v\n```", err))
		msg.ParseMode = "Markdown"
		b.API.Send(msg)
		return
	}

	// Save to user's conversation file
	userConvPath := filepath.Join(b.ConvDir, fmt.Sprintf("user_%d.json", chatID))
	if err := os.WriteFile(userConvPath, []byte(text), 0644); err != nil {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Failed to save: %v", err))
		b.API.Send(msg)
		return
	}

	session.State = "awaiting_video"

	stats := conv.GetStatistics()
	msg := tgbotapi.NewMessage(chatID,
		fmt.Sprintf("✅ JSON saved!\n\n"+
			"📊 Stats: %d comments (%d top-level, %d replies)\n\n"+
			"🎬 Send video ID or URL:",
			stats["total"], stats["top_level"], stats["replies"]))
	b.API.Send(msg)
}

// handleVideoID handles video ID input
func (b *Bot) handleVideoID(chatID int64, text string, session *Session) {
	videoID := extractVideoID(strings.TrimSpace(text))
	if videoID == "" {
		msg := tgbotapi.NewMessage(chatID, "❌ Invalid video ID. Try again:")
		b.API.Send(msg)
		return
	}

	session.State = "idle"
	go b.postComments(chatID, videoID)
}

// postComments runs the poster with live progress
func (b *Bot) postComments(chatID int64, videoID string) {
	userConvPath := filepath.Join(b.ConvDir, fmt.Sprintf("user_%d.json", chatID))

	initialMsg := tgbotapi.NewMessage(chatID,
		fmt.Sprintf("🚀 Starting...\n\nVideo: `%s`\n⏳ Initializing...", videoID))
	initialMsg.ParseMode = "Markdown"
	sentMsg, err := b.API.Send(initialMsg)
	if err != nil {
		return
	}
	messageID := sentMsg.MessageID

	cmd := exec.Command("go", "run", "cmd/poster/main.go",
		"-conversation", userConvPath,
		videoID)
	cmd.Dir = "."

	stdout, _ := cmd.StdoutPipe()
	cmd.Start()

	scanner := bufio.NewScanner(stdout)
	total := 0
	current := 0
	lastUpdate := time.Now()

	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "Total comments:") {
			fmt.Sscanf(line, "   • Total comments: %d", &total)
		}

		if strings.HasPrefix(line, "[") && strings.Contains(line, "/") {
			var curr, tot int
			if n, _ := fmt.Sscanf(line, "[%d/%d]", &curr, &tot); n == 2 {
				current = curr
				if tot > 0 {
					total = tot
				}

				if time.Since(lastUpdate) >= time.Second || current == total {
					percentage := float64(current) / float64(total) * 100
					bar := progressBar(current, total, 20)

					statusText := fmt.Sprintf(
						"🚀 *Posting Comments*\n\n"+
							"`%s` *%.0f%%*\n\n"+
							"📊 %d / %d posted\n\n"+
							"⏳ Please wait...",
						bar, percentage, current, total)

					editMsg := tgbotapi.NewEditMessageText(chatID, messageID, statusText)
					editMsg.ParseMode = "Markdown"
					b.API.Send(editMsg)
					lastUpdate = time.Now()
				}
			}
		}
	}

	cmd.Wait()

	// Final message
	bar := progressBar(total, total, 20)
	finalMsg := fmt.Sprintf(
		"✅ *Complete!*\n\n"+
			"`%s` *100%%*\n\n"+
			"📊 %d / %d posted\n\n"+
			"🔗 [View Video](https://youtube.com/watch?v=%s)\n\n"+
			"Send new JSON to post more!",
		bar, total, total, videoID)

	editMsg := tgbotapi.NewEditMessageText(chatID, messageID, finalMsg)
	editMsg.ParseMode = "Markdown"
	editMsg.DisableWebPagePreview = true
	b.API.Send(editMsg)
}

// progressBar creates a visual progress bar
func progressBar(current, total, length int) string {
	if total == 0 {
		return strings.Repeat("░", length)
	}
	filled := int(float64(current) / float64(total) * float64(length))
	if filled > length {
		filled = length
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", length-filled)
}

// extractVideoID extracts video ID from URL or returns as-is
func extractVideoID(input string) string {
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{11}$`, input); matched {
		return input
	}

	patterns := []string{
		`(?:youtube\.com/watch\?v=|youtu\.be/)([a-zA-Z0-9_-]{11})`,
		`youtube\.com/shorts/([a-zA-Z0-9_-]{11})`,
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