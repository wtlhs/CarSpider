package crawler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/wtlhs/CarSpider/pkg/headers"
	"github.com/wtlhs/CarSpider/pkg/utils"
)

// Client is an HTTP client with anti-scraping features
type Client struct {
	httpClient    *http.Client
	rateLimiter   *RateLimiter
	timeout       time.Duration
	maxRetries    int
	retryDelay    time.Duration
}

// NewClient creates a new HTTP client with the specified configuration
func NewClient(timeout time.Duration, maxRetries int, requestsPerSecond float64, maxConcurrent int) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				DisableCompression:  false,
				ForceAttemptHTTP2:   true,
			},
		},
		rateLimiter: NewRateLimiter(requestsPerSecond, maxConcurrent),
		timeout:     timeout,
		maxRetries:  maxRetries,
		retryDelay:  2 * time.Second,
	}
}

// PostJSON sends a POST request with JSON payload
func (c *Client) PostJSON(url string, payload interface{}) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	var resp *http.Response
	err = utils.Retry(func() error {
		// Wait for rate limiter
		ctx := context.Background()
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter error: %w", err)
		}
		defer c.rateLimiter.Release()

		req, err := http.NewRequest("POST", url, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		// Set headers
		commonHeaders := headers.GetCommonHeaders()
		for key, value := range commonHeaders {
			req.Header.Set(key, value)
		}
		req.Header.Set("Content-Type", "application/json")

		// Send request
		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}

		// Check status code
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			bodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
		}

		return nil
	}, c.maxRetries, c.retryDelay)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Get sends a GET request to the specified URL
func (c *Client) Get(url string) (*http.Response, error) {
	var resp *http.Response
	err := utils.Retry(func() error {
		// Wait for rate limiter
		ctx := context.Background()
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter error: %w", err)
		}
		defer c.rateLimiter.Release()

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		// Set headers for article page
		articleHeaders := headers.GetArticleHeaders()
		for key, value := range articleHeaders {
			req.Header.Set(key, value)
		}

		// Send request
		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}

		// Check status code
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			bodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
		}

		return nil
	}, c.maxRetries, c.retryDelay)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Close closes the HTTP client and releases resources
func (c *Client) Close() error {
	c.rateLimiter.Close()
	return nil
}
