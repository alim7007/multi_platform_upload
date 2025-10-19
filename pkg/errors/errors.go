package errors

import (
	"errors"
	"fmt"
)

// Common error types for the application.
var (
	// ErrNotFound indicates a requested resource was not found.
	ErrNotFound = errors.New("not found")
	
	// ErrAlreadyExists indicates a resource already exists.
	ErrAlreadyExists = errors.New("already exists")
	
	// ErrInvalidInput indicates invalid input was provided.
	ErrInvalidInput = errors.New("invalid input")
	
	// ErrUnauthorized indicates authentication is required.
	ErrUnauthorized = errors.New("unauthorized")
	
	// ErrForbidden indicates the operation is not allowed.
	ErrForbidden = errors.New("forbidden")
	
	// ErrInternal indicates an internal server error.
	ErrInternal = errors.New("internal error")
	
	// ErrTimeout indicates an operation timed out.
	ErrTimeout = errors.New("timeout")
	
	// ErrRateLimited indicates rate limiting is in effect.
	ErrRateLimited = errors.New("rate limited")
)

// AppError represents an application-level error with context.
type AppError struct {
	Code    string // Error code for programmatic handling
	Message string // Human-readable message
	Err     error  // Underlying error
	Details map[string]interface{} // Additional context
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error.
func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError.
func New(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// Wrap wraps an existing error with additional context.
func Wrap(err error, code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Details: make(map[string]interface{}),
	}
}

// WithDetail adds a key-value detail to the error.
func (e *AppError) WithDetail(key string, value interface{}) *AppError {
	e.Details[key] = value
	return e
}

// Is checks if the error matches a target error.
func (e *AppError) Is(target error) bool {
	return errors.Is(e.Err, target)
}

// YouTube-specific errors
var (
	ErrYouTubeAuth      = New("youtube_auth_failed", "YouTube authentication failed")
	ErrYouTubeAPI       = New("youtube_api_error", "YouTube API error")
	ErrYouTubeQuota     = New("youtube_quota_exceeded", "YouTube API quota exceeded")
	ErrCommentFailed    = New("comment_post_failed", "Failed to post comment")
	ErrUploadFailed     = New("upload_failed", "Failed to upload video")
)

// Configuration errors
var (
	ErrConfigLoad     = New("config_load_failed", "Failed to load configuration")
	ErrConfigInvalid  = New("config_invalid", "Configuration is invalid")
	ErrTokenNotFound  = New("token_not_found", "Authentication token not found")
)

// Conversation errors
var (
	ErrConversationLoad    = New("conversation_load_failed", "Failed to load conversation")
	ErrConversationInvalid = New("conversation_invalid", "Conversation is invalid")
)

// Telegram errors
var (
	ErrTelegramAuth = New("telegram_auth_failed", "Telegram authentication failed")
	ErrTelegramAPI  = New("telegram_api_error", "Telegram API error")
)

// IsNotFound checks if an error is a "not found" error.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsUnauthorized checks if an error is an "unauthorized" error.
func IsUnauthorized(err error) bool {
	return errors.Is(err, ErrUnauthorized)
}

// IsRateLimited checks if an error is a "rate limited" error.
func IsRateLimited(err error) bool {
	return errors.Is(err, ErrRateLimited)
}
