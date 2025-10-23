package telegram

import (
	"context"
	"os"
	"sync"

	"github.com/alim7007/youtube_project/internal/repository/conversation"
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
