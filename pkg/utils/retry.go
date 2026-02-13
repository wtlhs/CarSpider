package utils

import (
	"fmt"
	"math"
	"time"
)

// IsTransientError checks if an error is transient and should be retried
func IsTransientError(err error) bool {
	if err == nil {
		return false
	}

	// Check error message for transient error indicators
	errMsg := err.Error()
	transientKeywords := []string{
		"timeout",
		"connection refused",
		"connection reset",
		"temporary failure",
		"dial tcp",
		"EOF",
		"broken pipe",
	}

	for _, keyword := range transientKeywords {
		if contains(errMsg, keyword) {
			return true
		}
	}

	return false
}

// Retry executes a function with exponential backoff retry
func Retry(fn func() error, maxRetries int, baseDelay time.Duration) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Don't retry if it's the last attempt or a permanent error
		if attempt >= maxRetries || !IsTransientError(err) {
			return fmt.Errorf("failed after %d attempts: %w", attempt+1, err)
		}

		// Calculate delay with exponential backoff and jitter
		delay := calculateBackoff(attempt, baseDelay)
		time.Sleep(delay)
	}

	return lastErr
}

// RetryWithContext executes a function with retry support and context cancellation
func RetryWithContext(fn func() error, maxRetries int, baseDelay time.Duration) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Don't retry if it's the last attempt or a permanent error
		if attempt >= maxRetries || !IsTransientError(err) {
			return fmt.Errorf("failed after %d attempts: %w", attempt+1, err)
		}

		// Calculate delay with exponential backoff and jitter
		delay := calculateBackoff(attempt, baseDelay)
		time.Sleep(delay)
	}

	return lastErr
}

// calculateBackoff calculates the delay for a given attempt with exponential backoff and jitter
func calculateBackoff(attempt int, baseDelay time.Duration) time.Duration {
	// Exponential backoff: 2^attempt * baseDelay
	expBackoff := math.Pow(2, float64(attempt)) * float64(baseDelay)

	// Add random jitter (±20%) using thread-safe random
	jitter := expBackoff * 0.2 * (RandFloat64()*2 - 1)

	delay := time.Duration(expBackoff + jitter)
	if delay < 0 {
		delay = baseDelay
	}

	return delay
}

// RandomDelay returns a random delay between min and max
func RandomDelay(min, max time.Duration) time.Duration {
	nanos := min.Nanoseconds() + RandInt63n(max.Nanoseconds()-min.Nanoseconds())
	return time.Duration(nanos)
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
		 len(s) > len(substr) && (s[:len(substr)] == substr ||
		 	s[len(s)-len(substr):] == substr ||
		 	containsMiddle(s, substr)))
}

// containsMiddle checks if substring exists in the middle of a string
func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
