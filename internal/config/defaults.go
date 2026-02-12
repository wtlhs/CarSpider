package config

import "time"

// Default configuration values
const (
	// DefaultClassIDs is the default set of class IDs to crawl
	DefaultClassIDs = "21,22,23,25,26,27,28,32"

	// DefaultOutputDir is the default output directory
	DefaultOutputDir = "./output"

	// DefaultMaxConcurrent is the default maximum concurrent goroutines
	DefaultMaxConcurrent = 5

	// DefaultRequestsPerSecond is the default request rate
	DefaultRequestsPerSecond = 1.0

	// DefaultMinDelay is the default minimum delay between requests
	DefaultMinDelay = 2 * time.Second

	// DefaultMaxDelay is the default maximum delay between requests
	DefaultMaxDelay = 5 * time.Second

	// DefaultMaxRetries is the default maximum retry attempts
	DefaultMaxRetries = 4

	// DefaultRetryDelay is the default retry delay
	DefaultRetryDelay = 2 * time.Second

	// DefaultLogLevel is the default log level
	DefaultLogLevel = "INFO"

	// DefaultTimeout is the default HTTP timeout
	DefaultTimeout = 30 * time.Second

	// BaseURL is the gasgoo API endpoint
	BaseURL = "https://m.gasgoo.com/News2021/Index.aspx/GetNewsList"
)

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		ClassIDs:          []string{"21", "22", "23", "25", "26", "27", "28", "32"},
		BaseURL:           BaseURL,
		OutputDir:         DefaultOutputDir,
		Overwrite:         false,
		RequestsPerSecond: DefaultRequestsPerSecond,
		MaxConcurrent:     DefaultMaxConcurrent,
		MinDelay:          DefaultMinDelay,
		MaxDelay:          DefaultMaxDelay,
		MaxRetries:        DefaultMaxRetries,
		RetryDelay:        DefaultRetryDelay,
		LogLevel:          DefaultLogLevel,
		LogFile:           "",
		Timeout:           DefaultTimeout,
		Resume:            false,
	}
}
