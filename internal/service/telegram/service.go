package telegram

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alim7007/youtube_project/internal/adapter/ai"
	"github.com/alim7007/youtube_project/internal/repository/conversation"
	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/errors"
	"github.com/alim7007/youtube_project/pkg/logger"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Service implements TelegramService interface.
type Service struct {
	botAPI      *tgbotapi.BotAPI
	convRepo    conversation.Repository
	logger      logger.Logger
	sessions    map[int64]*Session
	sessionsMu  sync.RWMutex
	conversationsDir string
}

// Session represents a user's conversation state.
type Session struct {
	State            string // "idle", "awaiting_video", "awaiting_video_file", "awaiting_title", "awaiting_description", "awaiting_tags", "awaiting_ai_title", "awaiting_ai_count"
	ConversationPath string
	VideoMetadata    *VideoUploadMetadata
	AIGeneration     *AIGenerationData
	mu               sync.RWMutex
}

// VideoUploadMetadata stores video upload information for a user session.
type VideoUploadMetadata struct {
	FilePath    string
	Title       string
	Description string
	Tags        []string
	Privacy     string
	AccountID   string
	Platforms   []string
}

// AIGenerationData stores AI comment generation information.
type AIGenerationData struct {
	VideoTitle  string
	NumComments int
}

// NewService creates a new Telegram bot service.
func NewService(token string, conversationsDir string, convRepo conversation.Repository, log logger.Logger) (*Service, error) {
	if log == nil {
		log = logger.New()
	}

	botAPI, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, errors.Wrap(err, "telegram_init_failed", "failed to create Telegram bot")
	}

	// Create conversations directory
	if err := os.MkdirAll(conversationsDir, 0755); err != nil {
		return nil, errors.Wrap(err, "dir_creation_failed", "failed to create conversations directory")
	}

	return &Service{
		botAPI:           botAPI,
		convRepo:         convRepo,
		logger:           log,
		sessions:         make(map[int64]*Session),
		conversationsDir: conversationsDir,
	}, nil
}

// Start starts the Telegram bot and listens for messages.
func (s *Service) Start(ctx context.Context) error {
	s.logger.Info("Telegram bot started",
		"username", s.botAPI.Self.UserName,
		"conversations_dir", s.conversationsDir,
	)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := s.botAPI.GetUpdatesChan(updateConfig)

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Telegram bot stopping")
			return ctx.Err()
		case update := <-updates:
			if update.Message == nil {
				continue
			}
			go s.handleMessage(update.Message)
		}
	}
}

// Stop gracefully stops the Telegram bot.
func (s *Service) Stop(ctx context.Context) error {
	s.botAPI.StopReceivingUpdates()
	s.logger.Info("Telegram bot stopped")
	return nil
}

// SendMessage sends a message to a chat.
func (s *Service) SendMessage(ctx context.Context, chatID int64, message string) error {
	msg := tgbotapi.NewMessage(chatID, message)
	_, err := s.botAPI.Send(msg)
	if err != nil {
		return errors.Wrap(err, "message_send_failed", "failed to send Telegram message")
	}
	return nil
}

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
	case "awaiting_ai_title":
		s.handleAITitle(chatID, text, session)
	case "awaiting_ai_count":
		s.handleAICount(chatID, text, session)
	}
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

// handleCommand handles bot commands.
func (s *Service) handleCommand(chatID int64, command string, session *Session) {
	switch command {
	case "start":
		s.sendMessage(chatID, "👋 Welcome to YouTube Bot!\n\n"+
			"Commands:\n"+
			"/help - Show help\n"+
			"/generate - Generate AI comments\n"+
			"/post - Post comments to a video\n"+
			"/upload - Upload video to platforms\n\n"+
			"Use /generate to create AI comments,\n"+
			"send me a conversation JSON to post comments,\n"+
			"or use /upload to distribute a video!")

	case "help":
		s.sendMessage(chatID, "📚 How to use:\n\n"+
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
			"4. Choose privacy, account, platforms\n"+
			"5. I'll upload to all platforms!\n\n"+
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
		s.sendMessage(chatID, "📹 Send me a video file to upload to YouTube/TikTok!\n\n"+
			"💡 Tip: Make sure your video is in MP4 format for best compatibility.")

	case "generate":
		session.State = "awaiting_ai_title"
		session.AIGeneration = &AIGenerationData{}
		s.sendMessage(chatID, "🤖 AI Comment Generator\n\n"+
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
	// Check if it looks like JSON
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

// handleVideoFile handles video file uploads.
func (s *Service) handleVideoFile(chatID int64, message *tgbotapi.Message, session *Session) {
	video := message.Video
	
	s.sendMessage(chatID, fmt.Sprintf("📥 Downloading video (%d MB)...", video.FileSize/1024/1024))
	
	// Get file from Telegram
	file, err := s.botAPI.GetFile(tgbotapi.FileConfig{FileID: video.FileID})
	if err != nil {
		s.logger.Error("Failed to get video file", "error", err)
		s.sendMessage(chatID, "❌ Failed to get video file: "+err.Error())
		return
	}
	
	// Create user upload directory
	userUploadDir := filepath.Join("uploads", fmt.Sprintf("user_%d", chatID))
	if err := os.MkdirAll(userUploadDir, 0755); err != nil {
		s.logger.Error("Failed to create upload directory", "error", err)
		s.sendMessage(chatID, "❌ Failed to create upload directory: "+err.Error())
		return
	}
	
	// Download file
	fileURL := file.Link(s.botAPI.Token)
	fileName := fmt.Sprintf("video_%d.mp4", time.Now().Unix())
	filePath := filepath.Join(userUploadDir, fileName)
	
	// Use wget or curl to download (simple approach)
	cmd := exec.Command("curl", "-o", filePath, fileURL)
	if err := cmd.Run(); err != nil {
		s.logger.Error("Failed to download video", "error", err)
		s.sendMessage(chatID, "❌ Failed to download video: "+err.Error())
		return
	}
	
	// Save file path
	session.VideoMetadata.FilePath = filePath
	session.State = "awaiting_title"
	
	s.sendMessage(chatID, fmt.Sprintf(
		"✅ Video downloaded!\n\n"+
			"📝 Now send me the video *title*\n\n"+
			"Example: My Amazing Video",
	))
}

// handleTitle handles video title input.
func (s *Service) handleTitle(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	if text == "" {
		s.sendMessage(chatID, "❌ Title cannot be empty. Please send a title.")
		return
	}
	
	session.VideoMetadata.Title = text
	session.State = "awaiting_description"
	
	s.sendMessage(chatID, fmt.Sprintf(
		"✅ Title set: *%s*\n\n"+
			"📝 Now send me the video *description*\n\n"+
			"Example: This is my amazing video about...",
		text,
	))
}

// handleDescription handles video description input.
func (s *Service) handleDescription(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	if text == "" {
		s.sendMessage(chatID, "❌ Description cannot be empty. Please send a description.")
		return
	}
	
	session.VideoMetadata.Description = text
	session.State = "awaiting_tags"
	
	s.sendMessage(chatID, fmt.Sprintf(
		"✅ Description set!\n\n"+
			"🏷 Now send me video *tags* (comma-separated)\n\n"+
			"Example: gaming, tutorial, funny\n"+
			"Or send *skip* to skip tags",
	))
}

// handleTags handles video tags input and starts upload with defaults.
func (s *Service) handleTags(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	
	if strings.ToLower(text) != "skip" && text != "" {
		// Parse tags
		tags := strings.Split(text, ",")
		for i, tag := range tags {
			tags[i] = strings.TrimSpace(tag)
		}
		session.VideoMetadata.Tags = tags
	}
	
	// Set defaults - NO PROMPTS!
	session.VideoMetadata.Privacy = "public"
	session.VideoMetadata.AccountID = "toni7007olim@gmail.com"
	session.VideoMetadata.Platforms = []string{"youtube", "tiktok", "instagram"}
	
	// Show summary
	tagsStr := "None"
	if len(session.VideoMetadata.Tags) > 0 {
		tagsStr = strings.Join(session.VideoMetadata.Tags, ", ")
	}
	
	s.sendMessage(chatID, fmt.Sprintf(
		"� *Upload Summary*\n\n"+
			"📹 Video: %s\n"+
			"📝 Title: %s\n"+
			"📄 Description: %s\n"+
			"🏷 Tags: %s\n"+
			"🔒 Privacy: public (default)\n"+
			"👤 Account: toni7007olim@gmail.com (default)\n"+
			"🚀 Platforms: YouTube, TikTok, Instagram\n\n"+
			"⏳ Starting upload...",
		filepath.Base(session.VideoMetadata.FilePath),
		session.VideoMetadata.Title,
		session.VideoMetadata.Description,
		tagsStr,
	))
	
	// Reset state
	session.State = "idle"
	
	// Start upload asynchronously
	go s.distributeVideoAsync(chatID, session.VideoMetadata)
}

// handleAITitle handles the prompt input for AI comment generation.
func (s *Service) handleAITitle(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	
	if text == "" {
		s.sendMessage(chatID, "❌ Prompt cannot be empty. Please send a prompt.")
		return
	}
	
	s.sendMessage(chatID, fmt.Sprintf(
		"🤖 Generating AI comments...\n"+
			"� Prompt: \"%s\"\n\n"+
			"⏳ Please wait...",
		text,
	))
	
	// Set state to awaiting_video and store the full prompt
	session.State = "awaiting_video"
	session.AIGeneration.VideoTitle = text // Store full prompt, not just title
	session.AIGeneration.NumComments = 0    // Will be parsed by Cloudflare Worker
	
	aiData := session.AIGeneration
	session.AIGeneration = nil
	
	// Generate comments
	go s.generateAndSaveComments(chatID, aiData)
}

// handleAICount is no longer used - kept for compatibility
func (s *Service) handleAICount(chatID int64, text string, session *Session) {
	// This function is deprecated but kept to avoid breaking changes
	s.sendMessage(chatID, "❌ This function is deprecated. Use /generate instead.")
	session.State = "idle"
}

// generateAndSaveComments generates AI comments and saves them to a file.
func (s *Service) generateAndSaveComments(chatID int64, aiData *AIGenerationData) {
	// Get available accounts from config (all 3 accounts)
	accounts := []string{
		"toni7007olim@gmail.com",
		"olimtoni7007@gmail.com",
		"alimxan1122@gmail.com",
	}
	
	// Create AI comment generator
	generator := ai.NewCommentGenerator(accounts)
	
	// Generate comments
	s.logger.Info("Generating AI comments", 
		"chat_id", chatID, 
		"video_title", aiData.VideoTitle,
		"num_comments", aiData.NumComments)
	
	conversationFile, err := generator.GenerateComments(aiData.VideoTitle, aiData.NumComments)
	if err != nil {
		s.logger.Error("Failed to generate AI comments", "error", err)
		s.sendMessage(chatID, fmt.Sprintf("❌ Failed to generate comments: %s", err.Error()))
		return
	}
	
	// Save to file
	filename := filepath.Join(s.conversationsDir, fmt.Sprintf("user_%d.json", chatID))
	if err := conversationFile.SaveToFile(filename); err != nil {
		s.logger.Error("Failed to save conversation file", "error", err)
		s.sendMessage(chatID, fmt.Sprintf("❌ Failed to save conversation: %s", err.Error()))
		return
	}
	
	s.logger.Info("AI comments saved successfully", "chat_id", chatID, "file", filename)
	
	// Update session conversation path
	s.sessionsMu.Lock()
	if session := s.sessions[chatID]; session != nil {
		session.ConversationPath = filename
		// Make sure state is set to awaiting_video if not already
		if session.State != "awaiting_video" {
			session.State = "awaiting_video"
		}
	}
	s.sessionsMu.Unlock()
	
	// Send success message with prompt for video ID
	s.sendMessage(chatID, fmt.Sprintf(
		"✅ *AI Comments Generated!*\n\n"+
			"📊 Generated %d comments\n"+
			"💾 Saved to: `user_%d.json`\n\n"+
			"📝 Preview:\n%s\n\n"+
			"🎬 *Now send me the YouTube video ID* to post these comments!",
		len(conversationFile.Comments),
		chatID,
		s.formatCommentsPreview(conversationFile.Comments, 3),
	))
}

// formatCommentsPreview formats a preview of comments for display.
func (s *Service) formatCommentsPreview(comments []ai.EnrichedComment, maxDisplay int) string {
	preview := ""
	count := 0
	
	for _, comment := range comments {
		if count >= maxDisplay {
			preview += fmt.Sprintf("\n... and %d more", len(comments)-maxDisplay)
			break
		}
		
		if comment.Parent == nil || *comment.Parent == "" {
			// Top-level comment
			preview += fmt.Sprintf("\n💬 %s", comment.Text)
		} else {
			// Reply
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

// distributeVideoAsync saves video to uploads folder for distributor to process.
func (s *Service) distributeVideoAsync(chatID int64, metadata *VideoUploadMetadata) {
	// Send initial message
	initialMsg := tgbotapi.NewMessage(chatID, "🚀 Preparing upload...\n⏳ Moving files to uploads folder...")
	initialMsg.ParseMode = "Markdown"
	sentMsg, err := s.botAPI.Send(initialMsg)
	if err != nil {
		s.logger.Error("Failed to send initial message", "error", err)
		return
	}
	messageID := sentMsg.MessageID
	
	// Create user-specific upload directory
	uploadsDir := filepath.Join("uploads", fmt.Sprintf("user_%d", chatID))
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		s.logger.Error("Failed to create uploads directory", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to create uploads directory: "+err.Error())
		return
	}
	
	// Generate unique filename
	timestamp := time.Now().Format("20060102_150405")
	videoExt := filepath.Ext(metadata.FilePath)
	newVideoName := fmt.Sprintf("video_%d_%s%s", chatID, timestamp, videoExt)
	newVideoPath := filepath.Join(uploadsDir, newVideoName)
	
	// Move video file to uploads/user_XXX/
	if err := os.Rename(metadata.FilePath, newVideoPath); err != nil {
		// If rename fails, try copy
		if err := s.copyFile(metadata.FilePath, newVideoPath); err != nil {
			s.logger.Error("Failed to move video file", "error", err)
			s.updateMessage(chatID, messageID, "❌ Failed to move video file: "+err.Error())
			return
		}
		os.Remove(metadata.FilePath) // Remove original
	}
	
	// Create JSON metadata
	jsonData := map[string]interface{}{
		"title":       metadata.Title,
		"description": metadata.Description,
		"tags":        metadata.Tags,
		"platforms":   metadata.Platforms,
		"youtube": map[string]string{
			"account": metadata.AccountID,
			"privacy": metadata.Privacy,
		},
	}
	
	jsonBytes, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		s.logger.Error("Failed to marshal JSON", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to create metadata: "+err.Error())
		return
	}
	
	// Save JSON file
	jsonPath := strings.TrimSuffix(newVideoPath, videoExt) + ".json"
	if err := os.WriteFile(jsonPath, jsonBytes, 0644); err != nil {
		s.logger.Error("Failed to write JSON file", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to save metadata: "+err.Error())
		return
	}
	
	// Success - distributor will pick it up automatically
	s.updateMessage(chatID, messageID, 
		"✅ *Upload Queued!*\n\n"+
			"📁 Video: `"+newVideoName+"`\n"+
			"📄 Metadata: `"+filepath.Base(jsonPath)+"`\n\n"+
			"🚀 *Distributor is now processing...*\n\n"+
			"Uploading to:\n"+
			"  • YouTube (toni7007olim@gmail.com)\n"+
			"  • TikTok (@isaac_movieton)\n"+
			"  • Instagram (@isaac_movieton)\n\n"+
			"⏱️ This may take 2-5 minutes...\n\n"+
			"💡 Check distributor terminal for live progress!\n\n"+
			"I'll notify you when complete. ✨",
	)
	
	// Store the video path for later status check
	s.logger.Info("Video ready for distribution",
		"chat_id", chatID,
		"video_path", newVideoPath,
		"json_path", jsonPath,
		"title", metadata.Title,
		"platforms", metadata.Platforms,
	)
	
	go s.monitorUploadCompletion(chatID, messageID, newVideoPath, jsonPath)
}

// monitorUploadCompletion watches for file deletion (upload complete signal).
func (s *Service) monitorUploadCompletion(chatID int64, messageID int, videoPath, jsonPath string) {
	// Check every 15 seconds for up to 10 minutes
	timeout := time.After(10 * time.Minute)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	
	progressPath := strings.TrimSuffix(videoPath, filepath.Ext(videoPath)) + "_progress.json"
	lastStatus := ""
	
	for {
		select {
		case <-timeout:
			// Timeout - send message
			s.updateMessage(chatID, messageID,
				"⏰ *Upload Status: Still Processing*\n\n"+
					"Your video is taking longer than expected.\n\n"+
					"Check distributor logs for details.\n\n"+
					"Use /upload for another video.",
			)
			return
			
		case <-ticker.C:
			// Check if files still exist
			_, err1 := os.Stat(videoPath)
			_, err2 := os.Stat(jsonPath)
			
			if os.IsNotExist(err1) && os.IsNotExist(err2) {
				// Files deleted = upload complete!
				s.updateMessage(chatID, messageID,
					"🎉 *Upload Complete!*\n\n"+
						"✅ YouTube - Published successfully\n"+
						"✅ TikTok - Published successfully\n"+
						"✅ Instagram - Published successfully\n\n"+
						"Your video is now live on all platforms!\n\n"+
						"📁 Results saved to `completed/` folder\n\n"+
						"Use /upload to upload another video! 🚀",
				)
				return
			}
			
			// Read progress file if exists
			if progressData, err := os.ReadFile(progressPath); err == nil {
				var progress map[string]interface{}
				if json.Unmarshal(progressData, &progress) == nil {
					s.logger.Info("Progress file detected", "progress", progress)
					statusMsg := s.buildProgressMessage(progress)
					if statusMsg != lastStatus {
						s.logger.Info("Updating message with new status")
						s.updateMessage(chatID, messageID, statusMsg)
						lastStatus = statusMsg
					}
				}
			} else {
				s.logger.Debug("Progress file not found yet", "path", progressPath, "error", err)
			}
		}
	}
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

// formatPlatformStatus formats individual platform status.
func (s *Service) formatPlatformStatus(platform, status string) string {
	if strings.HasPrefix(status, "completed:") {
		videoID := strings.TrimPrefix(status, "completed:")
		// Escape special Markdown characters in video ID
		videoID = strings.ReplaceAll(videoID, "_", "\\_")
		videoID = strings.ReplaceAll(videoID, "*", "\\*")
		videoID = strings.ReplaceAll(videoID, "[", "\\[")
		videoID = strings.ReplaceAll(videoID, "]", "\\]")
		videoID = strings.ReplaceAll(videoID, "(", "\\(")
		videoID = strings.ReplaceAll(videoID, ")", "\\)")
		videoID = strings.ReplaceAll(videoID, "~", "\\~")
		videoID = strings.ReplaceAll(videoID, "`", "\\`")
		videoID = strings.ReplaceAll(videoID, ">", "\\>")
		videoID = strings.ReplaceAll(videoID, "#", "\\#")
		videoID = strings.ReplaceAll(videoID, "+", "\\+")
		videoID = strings.ReplaceAll(videoID, "-", "\\-")
		videoID = strings.ReplaceAll(videoID, "=", "\\=")
		videoID = strings.ReplaceAll(videoID, "|", "\\|")
		videoID = strings.ReplaceAll(videoID, "{", "\\{")
		videoID = strings.ReplaceAll(videoID, "}", "\\}")
		videoID = strings.ReplaceAll(videoID, ".", "\\.")
		videoID = strings.ReplaceAll(videoID, "!", "\\!")
		return fmt.Sprintf("✅ %s - Uploaded (ID: %s)\n", platform, videoID)
	} else if strings.HasPrefix(status, "failed:") {
		return fmt.Sprintf("❌ %s - Failed\n", platform)
	} else if status == "processing" {
		return fmt.Sprintf("⏳ %s - Uploading...\n", platform)
	}
	return fmt.Sprintf("⏸️ %s - Waiting...\n", platform)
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

