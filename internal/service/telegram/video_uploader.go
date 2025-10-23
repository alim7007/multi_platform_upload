package telegram

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// handleVideoFile handles video file upload from user.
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
	
	// Convert to absolute path
	absUserUploadDir, err := filepath.Abs(userUploadDir)
	if err != nil {
		s.logger.Error("Failed to get absolute path", "error", err, "chat_id", chatID)
		s.sendMessage(chatID, "❌ Failed to get absolute path: "+err.Error())
		return
	}
	filePath := filepath.Join(absUserUploadDir, fileName)
	
	s.logger.Info("Downloading video from Telegram",
		"chat_id", chatID,
		"file_size_mb", video.FileSize/1024/1024,
		"destination_path", filePath)
	
	// Use curl to download with verbose output
	cmd := exec.Command("curl", "-L", "-f", "-o", filePath, fileURL)
	output, err := cmd.CombinedOutput()
	if err != nil {
		s.logger.Error("Failed to download video",
			"chat_id", chatID,
			"url", fileURL,
			"path", filePath,
			"error", err,
			"curl_output", string(output))
		s.sendMessage(chatID, fmt.Sprintf("❌ Failed to download video: %s\n\nCurl output: %s", err.Error(), string(output)))
		return
	}
	
	// Verify the file was actually created
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		s.logger.Error("Video file not found after download",
			"path", filePath,
			"chat_id", chatID)
		s.sendMessage(chatID, "❌ Video download failed - file not created")
		return
	}
	
	s.logger.Info("Video downloaded successfully",
		"path", filePath,
		"chat_id", chatID)
	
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
		"📋 *Upload Summary*\n\n"+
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
	
	// Log and verify source file exists before moving
	s.logger.Info("Attempting to move video file",
		"source_path", metadata.FilePath,
		"destination_path", newVideoPath,
		"chat_id", chatID)
	
	// Check if source file exists
	if _, err := os.Stat(metadata.FilePath); os.IsNotExist(err) {
		s.logger.Error("Source video file does not exist",
			"path", metadata.FilePath,
			"chat_id", chatID,
			"error", err)
		s.updateMessage(chatID, messageID, 
			fmt.Sprintf("❌ Source video file not found: %s\n\nThe file may have been deleted or moved already.", metadata.FilePath))
		return
	}
	
	// Move video file to uploads/user_XXX/
	if err := os.Rename(metadata.FilePath, newVideoPath); err != nil {
		s.logger.Warn("Rename failed, attempting copy instead",
			"source", metadata.FilePath,
			"destination", newVideoPath,
			"error", err)
		// If rename fails, try copy
		if err := s.copyFile(metadata.FilePath, newVideoPath); err != nil {
			s.logger.Error("Failed to move video file",
				"source", metadata.FilePath,
				"destination", newVideoPath,
				"error", err)
			s.updateMessage(chatID, messageID, 
				fmt.Sprintf("❌ Failed to move video file\n\nSource: %s\nDestination: %s\nError: %s", 
					metadata.FilePath, newVideoPath, err.Error()))
			return
		}
		os.Remove(metadata.FilePath) // Remove original
		s.logger.Info("Video file copied successfully", "path", newVideoPath)
	} else {
		s.logger.Info("Video file moved successfully", "path", newVideoPath)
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
					
					// Check if all uploads have finished (success or failure)
					if platforms, ok := progress["platforms"].(map[string]interface{}); ok {
						allFinished := true
						hasFailures := false
						
						for _, status := range platforms {
							if statusStr, ok := status.(string); ok {
								if statusStr == "processing" || statusStr == "waiting" {
									allFinished = false
									break
								}
								if strings.HasPrefix(statusStr, "failed:") {
									hasFailures = true
								}
							}
						}
						
						// If all platforms finished, send final message and exit
						if allFinished {
							statusMsg := s.buildProgressMessage(progress)
							if hasFailures {
								statusMsg = "⚠️ *Upload Completed with Errors*\n\n" + statusMsg + 
									"\n\n📁 Check `completed/` folder for details\n" +
									"Use /upload for another video"
							} else {
								statusMsg = "🎉 *Upload Complete!*\n\n" + statusMsg + 
									"\n\n📁 Results saved to `completed/` folder\n" +
									"Use /upload to upload another video! 🚀"
							}
							s.updateMessage(chatID, messageID, statusMsg)
							s.logger.Info("All uploads finished, stopping monitor", "chat_id", chatID, "has_failures", hasFailures)
							return
						}
					}
					
					// Update status if changed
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
