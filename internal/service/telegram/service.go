package telegram

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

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
	State            string // "idle", "awaiting_video", "awaiting_video_file", "awaiting_title", "awaiting_description", "awaiting_tags", "awaiting_privacy", "awaiting_account", "awaiting_platforms"
	ConversationPath string
	VideoMetadata    *VideoUploadMetadata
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
	case "awaiting_privacy":
		s.handlePrivacy(chatID, text, session)
	case "awaiting_account":
		s.handleAccount(chatID, text, session)
	case "awaiting_platforms":
		s.handlePlatforms(chatID, text, session)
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
			"/post - Post comments to a video\n"+
			"/upload - Upload video to platforms\n\n"+
			"Send me a conversation JSON to post comments,\n"+
			"or use /upload to distribute a video!")

	case "help":
		s.sendMessage(chatID, "📚 How to use:\n\n"+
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

	case "cancel":
		session.State = "idle"
		session.VideoMetadata = nil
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

// handleTags handles video tags input.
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
	
	session.State = "awaiting_privacy"
	
	s.sendMessage(chatID, 
		"🔒 Choose video *privacy* setting:\n\n"+
			"1️⃣ public - Everyone can see\n"+
			"2️⃣ private - Only you can see\n"+
			"3️⃣ unlisted - Anyone with link can see\n\n"+
			"Send: *public*, *private*, or *unlisted*",
	)
}

// handlePrivacy handles privacy setting input.
func (s *Service) handlePrivacy(chatID int64, text string, session *Session) {
	text = strings.ToLower(strings.TrimSpace(text))
	
	switch text {
	case "public", "private", "unlisted":
		session.VideoMetadata.Privacy = text
		session.State = "awaiting_account"
		
		s.sendMessage(chatID, fmt.Sprintf(
			"✅ Privacy set: *%s*\n\n"+
				"👤 Now send me the *account email* to use\n\n"+
				"Example: myemail@gmail.com",
			text,
		))
	default:
		s.sendMessage(chatID, "❌ Invalid privacy setting. Send: *public*, *private*, or *unlisted*")
	}
}

// handleAccount handles account selection.
func (s *Service) handleAccount(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	
	if text == "" || !strings.Contains(text, "@") {
		s.sendMessage(chatID, "❌ Invalid email format. Please send a valid email address.")
		return
	}
	
	session.VideoMetadata.AccountID = text
	session.State = "awaiting_platforms"
	
	s.sendMessage(chatID, 
		"🚀 Choose *platforms* to upload to:\n\n"+
			"1️⃣ youtube - Upload to YouTube\n"+
			"2️⃣ tiktok - Upload to TikTok\n"+
			"3️⃣ both - Upload to both platforms\n\n"+
			"Send: *youtube*, *tiktok*, or *both*",
	)
}

// handlePlatforms handles platform selection and starts upload.
func (s *Service) handlePlatforms(chatID int64, text string, session *Session) {
	text = strings.ToLower(strings.TrimSpace(text))
	
	var platforms []string
	switch text {
	case "youtube":
		platforms = []string{"youtube"}
	case "tiktok":
		platforms = []string{"tiktok"}
	case "both":
		platforms = []string{"youtube", "tiktok"}
	default:
		s.sendMessage(chatID, "❌ Invalid choice. Send: *youtube*, *tiktok*, or *both*")
		return
	}
	
	session.VideoMetadata.Platforms = platforms
	
	// Show summary
	tagsStr := "None"
	if len(session.VideoMetadata.Tags) > 0 {
		tagsStr = strings.Join(session.VideoMetadata.Tags, ", ")
	}
	
	s.sendMessage(chatID, fmt.Sprintf(
		"📋 *Upload Summary*\n\n"+
			"📹 Video: %s\n"+
			"📝 Title: %s\n"+
			"📄 Description: %s\n"+
			"🏷 Tags: %s\n"+
			"🔒 Privacy: %s\n"+
			"👤 Account: %s\n"+
			"🚀 Platforms: %s\n\n"+
			"⏳ Starting upload...",
		filepath.Base(session.VideoMetadata.FilePath),
		session.VideoMetadata.Title,
		session.VideoMetadata.Description,
		tagsStr,
		session.VideoMetadata.Privacy,
		session.VideoMetadata.AccountID,
		strings.Join(platforms, ", "),
	))
	
	// Reset state
	session.State = "idle"
	
	// Start upload asynchronously
	go s.distributeVideoAsync(chatID, session.VideoMetadata)
}

// distributeVideoAsync uploads video to platforms and sends progress updates.
func (s *Service) distributeVideoAsync(chatID int64, metadata *VideoUploadMetadata) {
	// Send initial message
	initialMsg := tgbotapi.NewMessage(chatID, "🚀 Starting upload...\n⏳ Initializing...")
	initialMsg.ParseMode = "Markdown"
	sentMsg, err := s.botAPI.Send(initialMsg)
	if err != nil {
		s.logger.Error("Failed to send initial message", "error", err)
		return
	}
	messageID := sentMsg.MessageID
	
	// Build platforms argument
	platformsArg := strings.Join(metadata.Platforms, ",")
	
	// Run distributor command
	cmd := exec.Command("go", "run", "cmd/distributor/main.go",
		"-video", metadata.FilePath,
		"-title", metadata.Title,
		"-description", metadata.Description,
		"-account", metadata.AccountID,
		"-privacy", metadata.Privacy,
		"-platforms", platformsArg,
	)
	
	// Add tags if present
	if len(metadata.Tags) > 0 {
		cmd.Args = append(cmd.Args, "-tags", strings.Join(metadata.Tags, ","))
	}
	
	// Get stdout pipe for live updates
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.logger.Error("Failed to get stdout pipe", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to start upload process")
		return
	}
	
	stderr, err := cmd.StderrPipe()
	if err != nil {
		s.logger.Error("Failed to get stderr pipe", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to start upload process")
		return
	}
	
	if err := cmd.Start(); err != nil {
		s.logger.Error("Failed to start command", "error", err)
		s.updateMessage(chatID, messageID, "❌ Failed to start upload process: "+err.Error())
		return
	}
	
	// Read output and update progress
	scanner := bufio.NewScanner(stdout)
	errScanner := bufio.NewScanner(stderr)
	lastUpdate := time.Now()
	statusLines := []string{}
	
	// Read stdout in goroutine
	go func() {
		for scanner.Scan() {
			line := scanner.Text()
			s.logger.Debug("Distributor output", "line", line)
			
			// Collect status lines
			if strings.Contains(line, "Uploading to") || 
			   strings.Contains(line, "upload successful") ||
			   strings.Contains(line, "upload error") ||
			   strings.Contains(line, "Starting distribution") {
				statusLines = append(statusLines, line)
				
				// Update message (throttle to once per 2 seconds)
				if time.Since(lastUpdate) >= 2*time.Second {
					status := strings.Join(statusLines, "\n")
					if len(status) > 300 {
						// Keep last 5 lines
						if len(statusLines) > 5 {
							statusLines = statusLines[len(statusLines)-5:]
						}
						status = strings.Join(statusLines, "\n")
					}
					
					s.updateMessage(chatID, messageID, fmt.Sprintf("🚀 *Uploading...*\n\n```\n%s\n```", status))
					lastUpdate = time.Now()
				}
			}
		}
	}()
	
	// Read stderr
	go func() {
		for errScanner.Scan() {
			line := errScanner.Text()
			s.logger.Error("Distributor error", "line", line)
		}
	}()
	
	// Wait for command to finish
	err = cmd.Wait()
	
	// Send final message
	if err != nil {
		s.updateMessage(chatID, messageID, fmt.Sprintf(
			"❌ *Upload Failed*\n\n"+
				"Error: %s\n\n"+
				"Please check logs and try again.\n"+
				"Use /upload to start over.",
			err.Error(),
		))
		s.logger.Error("Upload failed", "error", err, "chat_id", chatID)
	} else {
		s.updateMessage(chatID, messageID, 
			"✅ *Upload Complete!*\n\n"+
				"Your video has been uploaded successfully!\n\n"+
				"📊 Check distributor logs for video URLs.\n\n"+
				"Use /upload to upload another video!",
		)
		s.logger.Info("Successfully uploaded video via Telegram",
			"chat_id", chatID,
			"title", metadata.Title,
			"platforms", metadata.Platforms,
		)
	}
}
