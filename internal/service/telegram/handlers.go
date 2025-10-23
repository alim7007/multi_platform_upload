package telegram

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// handleMessage handles incoming messages.
func (s *Service) handleMessage(message *tgbotapi.Message) {
	chatID := message.Chat.ID
	text := message.Text

	session := s.getOrCreateSession(chatID)

	session.mu.Lock()
	defer session.mu.Unlock()

	if message.IsCommand() {
		s.handleCommand(chatID, message.Command(), session)
		return
	}

	// Handle video file upload
	if message.Video != nil && session.State == "awaiting_video_file" {
		s.handleVideoFile(chatID, message, session)
		return
	}

	switch session.State {
	case "idle":
		s.handleJSON(chatID, text, session)
	case "awaiting_video":
		s.handleVideoID(chatID, text, session)
	case "awaiting_title":
		s.handleTitle(chatID, text, session)
	case "awaiting_description":
		s.handleDescription(chatID, text, session)
	case "awaiting_tags":
		s.handleTags(chatID, text, session)
	case "awaiting_ai_prompt":
		s.handleAITitle(chatID, text, session)
	}
}

// handleCommand handles bot commands.
func (s *Service) handleCommand(chatID int64, command string, session *Session) {
	switch command {
	case "start":
		s.sendMessage(chatID, 
			"👋 Welcome to YouTube Bot!\n\n"+
			"Commands:\n"+
			"/help - Show help\n"+
			"/generate - Generate AI comments\n"+
			"/post - Post comments to a video\n"+
			"/upload - Upload video to platforms\n\n"+
			"Use /generate to create AI comments,\n"+
			"send me a conversation JSON to post comments,\n"+
			"or use /upload to distribute a video!")

	case "help":
		s.sendMessage(chatID,
			"📚 How to use:\n\n"+
			"*For AI-Generated Comments:*\n"+
			"1. Use /generate command\n"+
			"2. Send prompt with title and count\n"+
			"   Example: \"Amazing cats, generate 5 comments\"\n"+
			"3. I'll generate and save them!\n"+
			"4. Send video ID to post\n\n"+
			"*For Comments:*\n"+
			"1. Send me a conversation JSON\n"+
			"2. I'll save it and ask for a video ID\n"+
			"3. Send the video ID\n"+
			"4. I'll post the comments!\n\n"+
			"*For Video Upload:*\n"+
			"1. Use /upload command\n"+
			"2. Send me a video file\n"+
			"3. I'll ask for title, description, tags\n"+
			"4. Video uploads to all platforms!\n\n"+
			"Commands:\n"+
			"/generate - Generate AI comments\n"+
			"/post - Start posting process\n"+
			"/upload - Start upload process\n"+
			"/cancel - Cancel current operation")

	case "post":
		if session.ConversationPath == "" {
			s.sendMessage(chatID, "❌ No conversation saved. Send me a conversation JSON first.")
		} else {
			session.State = "awaiting_video"
			s.sendMessage(chatID, "🎬 Send me the YouTube video ID (e.g., dQw4w9WgXcQ)")
		}

	case "upload":
		session.State = "awaiting_video_file"
		session.VideoMetadata = &VideoUploadMetadata{}
		s.sendMessage(chatID, 
			"📹 Send me a video file to upload to YouTube/TikTok!\n\n"+
			"💡 Tip: Make sure your video is in MP4 format for best compatibility.")

	case "generate":
		session.State = "awaiting_ai_prompt"
		session.AIGeneration = &AIGenerationData{}
		s.sendMessage(chatID, 
			"🤖 AI Comment Generator\n\n"+
			"📝 Send me your prompt:\n\n"+
			"Examples:\n"+
			"• \"Video title: Cat learns piano. Generate 5 comments\"\n"+
			"• \"Amazing dogs compilation, need 3 comments\"\n"+
			"• \"Funny videos 10 comments\"")

	case "cancel":
		session.State = "idle"
		session.VideoMetadata = nil
		session.AIGeneration = nil
		s.sendMessage(chatID, "✅ Operation cancelled. Back to idle.")

	default:
		s.sendMessage(chatID, "❓ Unknown command. Use /help for available commands.")
	}
}

// handleJSON handles conversation JSON input.
func (s *Service) handleJSON(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "{") {
		s.sendMessage(chatID, "❌ Please send a valid conversation JSON or use /help")
		return
	}

	s.logger.Info("Received JSON from user", "chat_id", chatID)

	// Save conversation to file
	filename := filepath.Join(s.conversationsDir, fmt.Sprintf("user_%d.json", chatID))
	if err := os.WriteFile(filename, []byte(text), 0644); err != nil {
		s.logger.Error("Failed to save conversation", "error", err)
		s.sendMessage(chatID, "❌ Failed to save conversation: "+err.Error())
		return
	}

	// Validate the conversation
	conv, err := s.convRepo.Load(filename)
	if err != nil {
		s.logger.Error("Invalid conversation JSON", "error", err)
		s.sendMessage(chatID, "❌ Invalid conversation JSON: "+err.Error())
		os.Remove(filename) // Clean up invalid file
		return
	}

	// Get statistics
	stats := conv.GetStatistics()

	session.ConversationPath = filename
	session.State = "awaiting_video"

	s.sendMessage(chatID, fmt.Sprintf(
		"✅ Conversation saved!\n\n"+
			"📊 Statistics:\n"+
			"• Total comments: %d\n"+
			"• Top-level: %d\n"+
			"• Replies: %d\n"+
			"• With mentions: %d\n\n"+
			"🎬 Now send me the YouTube video ID",
		stats.Total,
		stats.TopLevel,
		stats.Replies,
		stats.WithMentions,
	))
}

// handleVideoID handles video ID input and posts comments.
func (s *Service) handleVideoID(chatID int64, videoID string, session *Session) {
	videoID = strings.TrimSpace(videoID)
	
	if videoID == "" {
		s.sendMessage(chatID, "❌ Please send a valid video ID")
		return
	}

	s.logger.Info("Received video ID", "chat_id", chatID, "video_id", videoID)

	// Load the conversation
	if session.ConversationPath == "" {
		s.sendMessage(chatID, "❌ No conversation found. Please send a conversation JSON first.")
		session.State = "idle"
		return
	}

	conv, err := s.convRepo.Load(session.ConversationPath)
	if err != nil {
		s.logger.Error("Failed to load conversation", "error", err)
		s.sendMessage(chatID, "❌ Failed to load conversation: "+err.Error())
		session.State = "idle"
		return
	}

	// Send initial message
	stats := conv.GetStatistics()
	s.sendMessage(chatID, fmt.Sprintf(
		"🚀 Starting to post comments to video: %s\n\n"+
			"📊 Total: %d comments (%d top-level, %d replies)\n"+
			"⏳ Please wait...",
		videoID,
		stats.Total,
		stats.TopLevel,
		stats.Replies,
	))

	// Reset session state
	session.State = "idle"

	// Post comments asynchronously
	go s.postCommentsAsync(chatID, videoID, conv)
}

// formatCommentsPreview formats a preview of comments for display.
func formatCommentsPreview(comments []Comment, maxDisplay int) string {
	preview := ""
	count := 0
	
	for _, comment := range comments {
		if count >= maxDisplay {
			preview += fmt.Sprintf("\n... and %d more", len(comments)-maxDisplay)
			break
		}
		
		if comment.Parent == nil || *comment.Parent == "" {
			preview += fmt.Sprintf("\n💬 %s", comment.Text)
		} else {
			prefix := "  ↳"
			if comment.Mention != nil && *comment.Mention != "" {
				preview += fmt.Sprintf("\n%s @%s %s", prefix, *comment.Mention, comment.Text)
			} else {
				preview += fmt.Sprintf("\n%s %s", prefix, comment.Text)
			}
		}
		
		count++
	}
	
	return preview
}

// Comment represents a simplified comment structure for preview.
type Comment struct {
	ID      string
	Parent  *string
	Text    string
	Mention *string
}
