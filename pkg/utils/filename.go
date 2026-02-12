package utils

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// SanitizeFilename cleans a string to be used as a valid filename
func SanitizeFilename(name string) string {
	// Remove/replace invalid characters for Windows/Linux
	// Invalid: / \ : * ? " < > |
	invalid := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}

	result := name
	for _, char := range invalid {
		result = strings.ReplaceAll(result, char, "")
	}

	// Trim whitespace
	result = strings.TrimSpace(result)

	// Remove control characters
	result = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, result)

	// Limit length (Windows MAX_PATH = 260, leave room for path)
	if len(result) > 200 {
		result = result[:200]
	}

	// Remove leading/trailing dots
	result = strings.Trim(result, ".")

	// If empty after sanitization, use timestamp
	if result == "" {
		result = fmt.Sprintf("article-%d", time.Now().Unix())
	}

	return result
}

// TruncateWithEllipsis truncates a string to max length and adds ellipsis if needed
func TruncateWithEllipsis(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	// Leave room for ellipsis
	if maxLen > 3 {
		return s[:maxLen-3] + "..."
	}
	return s[:maxLen]
}
