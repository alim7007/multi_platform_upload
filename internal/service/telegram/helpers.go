package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// progressBar creates a visual progress bar.
func (s *Service) progressBar(current, total, length int) string {
	if total == 0 {
		return strings.Repeat("░", length)
	}
	filled := int(float64(current) / float64(total) * float64(length))
	if filled > length {
		filled = length
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", length-filled)
}

// updateMessage updates a Telegram message.
func (s *Service) updateMessage(chatID int64, messageID int, text string) {
	editMsg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	editMsg.ParseMode = "Markdown"
	editMsg.DisableWebPagePreview = true
	if _, err := s.botAPI.Send(editMsg); err != nil {
		s.logger.Error("Failed to update message", "error", err)
	}
}

// sendMessage is a helper to send messages.
func (s *Service) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := s.botAPI.Send(msg); err != nil {
		s.logger.Error("Failed to send message", "error", err, "chat_id", chatID)
	}
}

// copyFile copies a file from src to dst.
func (s *Service) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// formatPlatformStatus formats individual platform status.
func (s *Service) formatPlatformStatus(platform, status string) string {
	if strings.HasPrefix(status, "completed:") {
		videoID := strings.TrimPrefix(status, "completed:")
		// Escape special Markdown characters in video ID
		videoID = escapeMarkdown(videoID)
		return fmt.Sprintf("✅ %s - Uploaded (ID: %s)\n", platform, videoID)
	} else if strings.HasPrefix(status, "failed:") {
		return fmt.Sprintf("❌ %s - Failed\n", platform)
	} else if status == "processing" {
		return fmt.Sprintf("⏳ %s - Uploading...\n", platform)
	}
	return fmt.Sprintf("⏸️ %s - Waiting...\n", platform)
}

// buildProgressMessage builds a status message from progress data.
func (s *Service) buildProgressMessage(progress map[string]interface{}) string {
	msg := "🚀 *Upload in Progress...*\n\n"

	if platforms, ok := progress["platforms"].(map[string]interface{}); ok {
		// YouTube
		if status, ok := platforms["youtube"].(string); ok {
			msg += s.formatPlatformStatus("YouTube", status)
		}

		// TikTok
		if status, ok := platforms["tiktok"].(string); ok {
			msg += s.formatPlatformStatus("TikTok", status)
		}

		// Instagram
		if status, ok := platforms["instagram"].(string); ok {
			msg += s.formatPlatformStatus("Instagram", status)
		}
	}

	msg += "\n⏱️ Please wait...\n"
	msg += "💡 Check distributor terminal for detailed logs"

	return msg
}

// escapeMarkdown escapes special Markdown characters.
func escapeMarkdown(s string) string {
	replacements := []string{
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	}

	r := strings.NewReplacer(replacements...)
	return r.Replace(s)
}

// getOrCreateSession gets or creates a session for a chat.
func (s *Service) getOrCreateSession(chatID int64) *Session {
	s.sessionsMu.Lock()
	defer s.sessionsMu.Unlock()

	if s.sessions[chatID] == nil {
		s.sessions[chatID] = &Session{State: "idle"}
	}
	return s.sessions[chatID]
}

// unmarshallProgress unmarshalls progress JSON data.
func unmarshallProgress(data []byte) (map[string]interface{}, error) {
	var progress map[string]interface{}
	if err := json.Unmarshal(data, &progress); err != nil {
		return nil, err
	}
	return progress, nil
}
