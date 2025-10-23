package ai

import (
	"encoding/json"
	"os"

	"github.com/alim7007/youtube_project/pkg/errors"
)

// CommentGenerator generates AI comments and enriches them with account information.
type CommentGenerator struct {
	client   *Client
	accounts []string
}

// EnrichedComment represents a comment with all necessary fields for display and storage.
type EnrichedComment struct {
	ID      string  `json:"id"`
	Parent  *string `json:"parent"`
	Account string  `json:"account"`
	Text    string  `json:"text"`
	Mention *string `json:"mention"`
}

// ConversationFile represents the complete conversation file structure.
type ConversationFile struct {
	Comments []EnrichedComment `json:"comments"`
}

// NewCommentGenerator creates a new comment generator with the given accounts.
func NewCommentGenerator(accounts []string) *CommentGenerator {
	return &CommentGenerator{
		client:   NewClient(),
		accounts: accounts,
	}
}

// GenerateComments generates AI comments and enriches them with account assignments.
func (g *CommentGenerator) GenerateComments(videoTitle string, commentCount int) (*ConversationFile, error) {
	if len(g.accounts) == 0 {
		return nil, errors.New("no_accounts", "no accounts available for comment generation")
	}

	// Generate comments using AI
	aiComments, err := g.client.GenerateComments(videoTitle, commentCount)
	if err != nil {
		return nil, errors.Wrap(err, "ai_generation_failed", "failed to generate AI comments")
	}

	// Convert to domain conversation
	conversation, err := ConvertToConversation(aiComments, g.accounts)
	if err != nil {
		return nil, errors.Wrap(err, "conversion_failed", "failed to convert AI comments to conversation")
	}

	// Convert domain comments to enriched comments for the file
	enrichedComments := make([]EnrichedComment, 0, len(conversation.Comments))
	for _, comment := range conversation.Comments {
		enriched := EnrichedComment{
			ID:      comment.ID,
			Account: comment.AccountID,
			Text:    comment.Text,
		}

		// Handle parent (convert from *string to *string for consistency)
		if comment.ParentID != nil {
			enriched.Parent = comment.ParentID
		}

		// Handle mention
		if comment.Mention != nil {
			enriched.Mention = comment.Mention
		}

		enrichedComments = append(enrichedComments, enriched)
	}

	return &ConversationFile{
		Comments: enrichedComments,
	}, nil
}

// SaveToFile saves the conversation file to disk.
func (cf *ConversationFile) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return errors.Wrap(err, "marshal_failed", "failed to marshal conversation file")
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return errors.Wrap(err, "write_failed", "failed to write conversation file")
	}

	return nil
}

// LoadFromFile loads a conversation file from disk.
func LoadConversationFile(filename string) (*ConversationFile, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.Wrap(err, "read_failed", "failed to read conversation file")
	}

	var cf ConversationFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return nil, errors.Wrap(err, "unmarshal_failed", "failed to unmarshal conversation file")
	}

	return &cf, nil
}
