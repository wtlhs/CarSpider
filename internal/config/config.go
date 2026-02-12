package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the application configuration
type Config struct {
	// Target configuration
	ClassIDs []string
	BaseURL  string

	// Output configuration
	OutputDir string
	Overwrite bool

	// Rate limiting
	RequestsPerSecond float64
	MaxConcurrent     int
	MinDelay          time.Duration
	MaxDelay          time.Duration

	// Retry configuration
	MaxRetries int
	RetryDelay time.Duration

	// Logging
	LogLevel string
	LogFile  string

	// HTTP
	Timeout time.Duration

	// Resume
	Resume bool

	// Date filter
	CutoffDate time.Time
}

// Load loads and validates configuration from CLI flags and environment
func Load() (*Config, error) {
	cfg := &Config{}

	// Define CLI flags
	classIDs := flag.String("class-ids", "21,22,23,25,26,27,28,32", "Comma-separated class IDs")
	output := flag.String("output", "./output", "Output directory")
	maxConcurrent := flag.Int("max-concurrent", 5, "Max concurrent goroutines")
	reqsPerSec := flag.Float64("requests-per-second", 1.0, "Requests per second limit")
	minDelay := flag.Duration("min-delay", 2*time.Second, "Minimum delay between requests")
	maxDelay := flag.Duration("max-delay", 5*time.Second, "Maximum delay between requests")
	maxRetries := flag.Int("max-retries", 4, "Max retry attempts")
	overwrite := flag.Bool("overwrite", false, "Overwrite existing files")
	resume := flag.Bool("resume", false, "Skip existing articles (resume mode)")
	logLevel := flag.String("log-level", "INFO", "Log level (DEBUG/INFO/WARN/ERROR)")
	logFile := flag.String("log-file", "", "Log file path")
	timeout := flag.Duration("timeout", 30*time.Second, "HTTP request timeout")
	cutoffDate := flag.String("cutoff-date", "2025-02-01", "Cutoff date (YYYY-MM-DD), stop when article is older than this")

	flag.Parse()

	// Parse class IDs
	cfg.ClassIDs = parseClassIDs(*classIDs)
	if len(cfg.ClassIDs) == 0 {
		return nil, fmt.Errorf("no valid class IDs provided")
	}

	// Set output directory
	cfg.OutputDir = *output
	cfg.Overwrite = *overwrite
	cfg.Resume = *resume

	// Set rate limiting
	cfg.MaxConcurrent = *maxConcurrent
	cfg.RequestsPerSecond = *reqsPerSec
	cfg.MinDelay = *minDelay
	cfg.MaxDelay = *maxDelay

	// Set retry configuration
	cfg.MaxRetries = *maxRetries
	cfg.RetryDelay = 2 * time.Second

	// Set logging
	cfg.LogLevel = *logLevel
	cfg.LogFile = *logFile

	// Set HTTP timeout
	cfg.Timeout = *timeout

	// Parse and set cutoff date
	if *cutoffDate != "" {
		parsedDate, err := time.Parse("2006-01-02", *cutoffDate)
		if err != nil {
			return nil, fmt.Errorf("invalid cutoff-date format, expected YYYY-MM-DD: %w", err)
		}
		cfg.CutoffDate = parsedDate
	} else {
		// Default to 2025-02-01 if not specified
		cfg.CutoffDate, _ = time.Parse("2006-01-02", "2025-02-01")
	}

	// Set base URL
	cfg.BaseURL = "https://m.gasgoo.com/News2021/Index.aspx/GetNewsList"

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	// Validate class IDs
	if len(c.ClassIDs) == 0 {
		return fmt.Errorf("at least one class ID is required")
	}

	// Validate concurrent limit
	if c.MaxConcurrent < 1 {
		return fmt.Errorf("max-concurrent must be at least 1")
	}
	if c.MaxConcurrent > 20 {
		return fmt.Errorf("max-concurrent cannot exceed 20 (to avoid overwhelming the server)")
	}

	// Validate rate limit
	if c.RequestsPerSecond < 0.1 {
		return fmt.Errorf("requests-per-second must be at least 0.1")
	}

	// Validate delays
	if c.MinDelay < 0 {
		return fmt.Errorf("min-delay cannot be negative")
	}
	if c.MaxDelay < c.MinDelay {
		return fmt.Errorf("max-delay must be greater than or equal to min-delay")
	}

	// Validate retries
	if c.MaxRetries < 0 {
		return fmt.Errorf("max-retries cannot be negative")
	}

	// Validate log level
	validLogLevels := map[string]bool{
		"DEBUG": true,
		"INFO":  true,
		"WARN":  true,
		"ERROR": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log level: %s", c.LogLevel)
	}

	// Validate timeout
	if c.Timeout < time.Second {
		return fmt.Errorf("timeout must be at least 1 second")
	}

	return nil
}

// parseClassIDs parses comma-separated class IDs from string
func parseClassIDs(input string) []string {
	parts := strings.Split(input, ",")
	var ids []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			// Validate it's a number
			if _, err := strconv.Atoi(part); err == nil {
				ids = append(ids, part)
			}
		}
	}
	return ids
}

// GetEnvOrDefault returns environment variable value or default
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
