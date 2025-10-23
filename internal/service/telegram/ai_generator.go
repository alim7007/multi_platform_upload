package telegram

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/alim7007/youtube_project/internal/adapter/ai"
)

// handleAITitle handles the prompt input for AI comment generation.
func (s *Service) handleAITitle(chatID int64, text string, session *Session) {
	text = strings.TrimSpace(text)
	
	if text == "" {
		s.sendMessage(chatID, "❌ Prompt cannot be empty. Please send a prompt.")
		return
	}
	
	s.sendMessage(chatID, fmt.Sprintf(
		"🤖 Generating AI comments...\n"+
			"💭 Prompt: \"%s\"\n\n"+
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
