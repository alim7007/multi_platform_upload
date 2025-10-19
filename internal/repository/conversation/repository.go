package conversation

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/alim7007/youtube_project/pkg/domain"
)

// Repository provides access to conversation storage.
type Repository interface {
	Load(path string) (*domain.Conversation, error)
	Save(path string, conversation *domain.Conversation) error
}

// FileRepository implements Repository using file system.
type FileRepository struct{}

// NewFileRepository creates a new file-based conversation repository.
func NewFileRepository() Repository {
	return &FileRepository{}
}

// conversationDTO is the JSON structure for serialization.
type conversationDTO struct {
	Comments []commentDTO `json:"comments"`
}

// commentDTO is the JSON structure for a comment.
type commentDTO struct {
	ID      string  `json:"id"`
	Parent  *string `json:"parent"`
	Account string  `json:"account"`
	Text    string  `json:"text"`
	Mention *string `json:"mention"`
}

// Load reads and parses a conversation from a JSON file.
func (r *FileRepository) Load(path string) (*domain.Conversation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read conversation file %s: %w", path, err)
	}

	var dto conversationDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return nil, fmt.Errorf("failed to parse conversation: %w", err)
	}

	// Convert DTO to domain model
	conv := domain.NewConversation()
	for _, commentDTO := range dto.Comments {
		comment := &domain.Comment{
			ID:        commentDTO.ID,
			ParentID:  commentDTO.Parent,
			AccountID: commentDTO.Account,
			Text:      commentDTO.Text,
			Mention:   commentDTO.Mention,
		}
		if err := conv.AddComment(comment); err != nil {
			return nil, fmt.Errorf("invalid comment %s: %w", comment.ID, err)
		}
	}

	// Validate the entire conversation
	if err := conv.Validate(); err != nil {
		return nil, fmt.Errorf("conversation validation failed: %w", err)
	}

	return conv, nil
}

// Save writes a conversation to a JSON file.
func (r *FileRepository) Save(path string, conversation *domain.Conversation) error {
	// Convert domain model to DTO
	dto := conversationDTO{
		Comments: make([]commentDTO, len(conversation.Comments)),
	}

	for i, comment := range conversation.Comments {
		dto.Comments[i] = commentDTO{
			ID:      comment.ID,
			Parent:  comment.ParentID,
			Account: comment.AccountID,
			Text:    comment.Text,
			Mention: comment.Mention,
		}
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal conversation: %w", err)
	}

	// Write to file
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write conversation file: %w", err)
	}

	return nil
}

// LoadOrCreate loads a conversation or creates an empty one if it doesn't exist.
func (r *FileRepository) LoadOrCreate(path string) (*domain.Conversation, error) {
	conv, err := r.Load(path)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.NewConversation(), nil
		}
		return nil, err
	}
	return conv, nil
}
