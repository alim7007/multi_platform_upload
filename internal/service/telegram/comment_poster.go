package telegram

import (
	"bufio"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/pkg/domain"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// postCommentsAsync posts comments and sends progress updates.
func (s *Service) postCommentsAsync(chatID int64, videoID string, conv *domain.Conversation) {
	// Get conversation file path
	userConvPath := filepath.Join(s.conversationsDir, fmt.Sprintf("user_%d.json", chatID))

	// Send initial message
	initialMsg := tgbotapi.NewMessage(chatID,
		fmt.Sprintf("🚀 Starting...\n\nVideo: `%s`\n⏳ Initializing...", videoID))
	initialMsg.ParseMode = "Markdown"
	sentMsg, err := s.botAPI.Send(initialMsg)
	if err != nil {
		s.logger.Error("Failed to send initial message", "error", err)
		return
	}
	messageID := sentMsg.MessageID

	// Run poster command
	cmd := exec.Command("go", "run", "cmd/poster/main.go",
		"-conversation", userConvPath,
		videoID)

	// Get stdout pipe for live updates
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.logger.Error("Failed to get stdout pipe", "error", err)
		return
	}

	if err := cmd.Start(); err != nil {
		s.logger.Error("Failed to start command", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to start posting process")
		return
	}

	// Read output and update progress
	scanner := bufio.NewScanner(stdout)
	total := 0
	current := 0
	lastUpdate := time.Now()

	for scanner.Scan() {
		line := scanner.Text()

		// Parse total comments
		if strings.Contains(line, "Total comments:") {
			fmt.Sscanf(line, "   • Total comments: %d", &total)
		}

		// Parse progress [1/3]
		if strings.HasPrefix(line, "[") && strings.Contains(line, "/") {
			var curr, tot int
			if n, _ := fmt.Sscanf(line, "[%d/%d]", &curr, &tot); n == 2 {
				current = curr
				if tot > 0 {
					total = tot
				}

				// Update message (throttle to once per second or at completion)
				if time.Since(lastUpdate) >= time.Second || current == total {
					percentage := float64(current) / float64(total) * 100
					bar := s.progressBar(current, total, 20)

					statusText := fmt.Sprintf(
						"🚀 *Posting Comments*\n\n"+
							"`%s` *%.0f%%*\n\n"+
							"📊 %d / %d posted\n\n"+
							"⏳ Please wait...",
						bar, percentage, current, total)

					s.updateMessage(chatID, messageID, statusText)
					lastUpdate = time.Now()
				}
			}
		}
	}

	// Wait for command to finish
	cmd.Wait()

	// Send final message
	bar := s.progressBar(total, total, 20)
	finalMsg := fmt.Sprintf(
		"✅ *Complete!*\n\n"+
			"`%s` *100%%*\n\n"+
			"📊 %d / %d posted\n\n"+
			"🔗 [View Video](https://youtube.com/watch?v=%s)\n\n"+
			"Send new JSON to post more!",
		bar, total, total, videoID)

	s.updateMessage(chatID, messageID, finalMsg)

	s.logger.Info("Successfully posted comments via Telegram",
		"chat_id", chatID,
		"video_id", videoID,
		"total_comments", total,
	)
}
