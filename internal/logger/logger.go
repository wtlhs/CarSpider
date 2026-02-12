package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// parseLogLevel parses a log level from string
func parseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARN":
		return WARN
	case "ERROR":
		return ERROR
	default:
		return INFO
	}
}

// Logger is a thread-safe structured logger
type Logger struct {
	mu       sync.Mutex
	writer   io.Writer
	level    LogLevel
	file     *os.File
}

// New creates a new logger with the specified level and optional file path
func New(level string, filePath string) (*Logger, error) {
	log := &Logger{
		level: parseLogLevel(level),
		writer: os.Stdout,
	}

	if filePath != "" {
		file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		log.file = file
		// Write to both stdout and file
		log.writer = io.MultiWriter(os.Stdout, file)
	}

	return log, nil
}

// Close closes the log file if one was opened
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// log writes a log message at the specified level
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "[%s] [%s] %s\n", timestamp, level.String(), message)
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Progress logs progress information
func (l *Logger) Progress(current, total int, message string) {
	percentage := float64(current) / float64(total) * 100
	l.Info("%s: %d/%d (%.1f%%)", message, current, total, percentage)
}

// Summary logs a summary of the crawling operation
func (l *Logger) Summary(saved, skipped, errors int) {
	l.Info("========================================")
	l.Info("Crawling completed")
	l.Info("Saved: %d articles", saved)
	l.Info("Skipped: %d articles", skipped)
	l.Info("Errors: %d", errors)
	l.Info("========================================")
}
