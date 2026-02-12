package crawler

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// RateLimiter controls the rate of requests using token bucket algorithm
type RateLimiter struct {
	requestsPerSecond float64
	maxConcurrent     int
	semaphore         chan struct{}
	ticker            *time.Ticker
	mu                sync.Mutex
	lastRequestTime   time.Time
	closed            bool
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerSecond float64, maxConcurrent int) *RateLimiter {
	// Calculate interval between requests
	interval := time.Duration(float64(time.Second) / requestsPerSecond)

	return &RateLimiter{
		requestsPerSecond: requestsPerSecond,
		maxConcurrent:     maxConcurrent,
		semaphore:         make(chan struct{}, maxConcurrent),
		ticker:            time.NewTicker(interval),
		lastRequestTime:   time.Now(),
		closed:            false,
	}
}

// Wait waits until a request is allowed
func (r *RateLimiter) Wait(ctx context.Context) error {
	if r.closed {
		return fmt.Errorf("rate limiter is closed")
	}

	// Acquire semaphore slot (concurrent limit)
	select {
	case r.semaphore <- struct{}{}:
	case <-ctx.Done():
		return fmt.Errorf("context cancelled while waiting for semaphore")
	}

	// Wait for rate limit (time-based)
	r.mu.Lock()
	timeSinceLastRequest := time.Since(r.lastRequestTime)
	r.mu.Unlock()

	// If we need to wait for rate limiting, do so
	minInterval := time.Duration(float64(time.Second) / r.requestsPerSecond)
	if timeSinceLastRequest < minInterval {
		waitTime := minInterval - timeSinceLastRequest

		select {
		case <-r.ticker.C:
		case <-time.After(waitTime):
		case <-ctx.Done():
			// Release semaphore before returning
			<-r.semaphore
			return fmt.Errorf("context cancelled while waiting for rate limit")
		}
	}

	r.mu.Lock()
	r.lastRequestTime = time.Now()
	r.mu.Unlock()

	return nil
}

// Release releases a request slot
func (r *RateLimiter) Release() {
	if !r.closed {
		select {
		case <-r.semaphore:
		default:
		}
	}
}

// Close closes the rate limiter
func (r *RateLimiter) Close() {
	r.closed = true
	r.ticker.Stop()
	close(r.semaphore)
}

// GetStats returns statistics about the rate limiter
func (r *RateLimiter) GetStats() map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	return map[string]interface{}{
		"requests_per_second": r.requestsPerSecond,
		"max_concurrent":      r.maxConcurrent,
		"active_requests":     len(r.semaphore),
		"last_request_time":   r.lastRequestTime,
	}
}
