package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

// Level represents the severity level of a log message.
type Level int

const (
	// LevelDebug is for detailed debugging information.
	LevelDebug Level = iota
	// LevelInfo is for general informational messages.
	LevelInfo
	// LevelWarn is for warning messages.
	LevelWarn
	// LevelError is for error messages.
	LevelError
	// LevelFatal is for fatal error messages.
	LevelFatal
)

// String returns the string representation of the log level.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger is the interface for logging.
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Fatal(msg string, args ...interface{})
	With(key string, value interface{}) Logger
}

// StandardLogger implements Logger using Go's standard log package.
type StandardLogger struct {
	logger *log.Logger
	level  Level
	fields map[string]interface{}
}

// NewStandardLogger creates a new standard logger.
func NewStandardLogger(w io.Writer, level Level) *StandardLogger {
	return &StandardLogger{
		logger: log.New(w, "", 0), // We'll format timestamps ourselves
		level:  level,
		fields: make(map[string]interface{}),
	}
}

// New creates a new logger with INFO level by default.
func New() Logger {
	return NewStandardLogger(os.Stdout, LevelInfo)
}

// NewWithLevel creates a new logger with the specified level.
func NewWithLevel(level Level) Logger {
	return NewStandardLogger(os.Stdout, level)
}

// Debug logs a debug message.
func (l *StandardLogger) Debug(msg string, args ...interface{}) {
	l.log(LevelDebug, msg, args...)
}

// Info logs an info message.
func (l *StandardLogger) Info(msg string, args ...interface{}) {
	l.log(LevelInfo, msg, args...)
}

// Warn logs a warning message.
func (l *StandardLogger) Warn(msg string, args ...interface{}) {
	l.log(LevelWarn, msg, args...)
}

// Error logs an error message.
func (l *StandardLogger) Error(msg string, args ...interface{}) {
	l.log(LevelError, msg, args...)
}

// Fatal logs a fatal message and exits the program.
func (l *StandardLogger) Fatal(msg string, args ...interface{}) {
	l.log(LevelFatal, msg, args...)
	os.Exit(1)
}

// With adds a key-value pair to the logger context.
func (l *StandardLogger) With(key string, value interface{}) Logger {
	newFields := make(map[string]interface{})
	for k, v := range l.fields {
		newFields[k] = v
	}
	newFields[key] = value
	
	return &StandardLogger{
		logger: l.logger,
		level:  l.level,
		fields: newFields,
	}
}

// log logs a message at the specified level.
func (l *StandardLogger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}

	// Format timestamp
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	
	// Format message
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	
	// Add caller information for errors
	caller := ""
	if level >= LevelError {
		_, file, line, ok := runtime.Caller(2)
		if ok {
			// Get just the filename, not the full path
			parts := strings.Split(file, "/")
			file = parts[len(parts)-1]
			caller = fmt.Sprintf(" [%s:%d]", file, line)
		}
	}
	
	// Format fields
	fieldsStr := ""
	if len(l.fields) > 0 {
		var parts []string
		for k, v := range l.fields {
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
		fieldsStr = " " + strings.Join(parts, " ")
	}
	
	// Format level with color emoji
	levelStr := formatLevel(level)
	
	// Log the message
	output := fmt.Sprintf("%s %s %s%s%s", timestamp, levelStr, msg, fieldsStr, caller)
	l.logger.Println(output)
}

// formatLevel formats the log level with an emoji prefix.
func formatLevel(level Level) string {
	switch level {
	case LevelDebug:
		return "🔍 [DEBUG]"
	case LevelInfo:
		return "ℹ️  [INFO] "
	case LevelWarn:
		return "⚠️  [WARN] "
	case LevelError:
		return "❌ [ERROR]"
	case LevelFatal:
		return "💀 [FATAL]"
	default:
		return fmt.Sprintf("[%s]", level.String())
	}
}

// Global default logger
var defaultLogger = New()

// SetDefault sets the default logger.
func SetDefault(logger Logger) {
	defaultLogger = logger
}

// Debug logs a debug message using the default logger.
func Debug(msg string, args ...interface{}) {
	defaultLogger.Debug(msg, args...)
}

// Info logs an info message using the default logger.
func Info(msg string, args ...interface{}) {
	defaultLogger.Info(msg, args...)
}

// Warn logs a warning message using the default logger.
func Warn(msg string, args ...interface{}) {
	defaultLogger.Warn(msg, args...)
}

// Error logs an error message using the default logger.
func Error(msg string, args ...interface{}) {
	defaultLogger.Error(msg, args...)
}

// Fatal logs a fatal message using the default logger and exits.
func Fatal(msg string, args ...interface{}) {
	defaultLogger.Fatal(msg, args...)
}
