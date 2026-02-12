package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"

	"github.com/wtlhs/CarSpider/internal/config"
	"github.com/wtlhs/CarSpider/internal/crawler"
	"github.com/wtlhs/CarSpider/internal/models"
	"github.com/wtlhs/CarSpider/internal/repository"
	"github.com/wtlhs/CarSpider/pkg/utils"
)

const (
	// Version is the application version
	Version = "1.0.0-test"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Println("=========================================")
	log.Println("CarSpider Test Mode - 2 Pages Only")
	log.Println("=========================================")

	// Test configuration - only class 23, 2 pages max
	classID := "23"
	maxPages := 2
	outputDir := "./test_output"

	log.Printf("Configuration:")
	log.Printf("  Class ID: %s", classID)
	log.Printf("  Max Pages: %d", maxPages)
	log.Printf("  Output: %s", outputDir)

	// Initialize components
	cfg := &config.Config{
		ClassIDs:          []string{classID},
		BaseURL:           "https://m.gasgoo.com/News2021/Index.aspx/GetNewsList",
		OutputDir:         outputDir,
		Overwrite:         false,
		RequestsPerSecond: 1.0,
		MaxConcurrent:     2, // Lower for testing
		MinDelay:          2 * time.Second,
		MaxDelay:          5 * time.Second,
		MaxRetries:        4,
		RetryDelay:        2 * time.Second,
		LogLevel:          "DEBUG",
		Timeout:           30 * time.Second,
		Resume:            false,
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Initialize client
	log.Println("Initializing HTTP client...")
	client := crawler.NewClient(cfg.Timeout, cfg.MaxRetries, cfg.RequestsPerSecond, cfg.MaxConcurrent)
	defer client.Close()

	scraper := crawler.NewScraper(client)

	repo, err := repository.NewFileRepository(cfg.OutputDir, cfg.Overwrite)
	if err != nil {
		log.Fatalf("Failed to create repository: %v", err)
	}

	// Setup context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Run test crawl
	stats := runTestCrawl(ctx, classID, maxPages, cfg, client, scraper, repo)

	// Print summary
	log.Println("=========================================")
	log.Println("Test Completed!")
	log.Printf("Pages attempted: %d", maxPages)
	log.Printf("Articles saved: %d", stats.Saved)
	log.Printf("Articles skipped: %d", stats.Skipped)
	log.Printf("Errors: %d", stats.Errors)
	log.Println("=========================================")
	log.Printf("Output directory: %s", outputDir)
}

// Stats holds crawling statistics
type Stats struct {
	Saved   int
	Skipped int
	Errors  int
	Pages   int
	mu      sync.Mutex
}

// runTestCrawl runs a limited test crawl
func runTestCrawl(
	ctx context.Context,
	classID string,
	maxPages int,
	cfg *config.Config,
	client *crawler.Client,
	scraper *crawler.Scraper,
	repo repository.Repository,
) *Stats {
	stats := &Stats{}

	paginator := crawler.NewPaginator(classID)

	for paginator.HasMore() && stats.Pages < maxPages {
		select {
		case <-ctx.Done():
			log.Println("Context cancelled")
			return stats
		default:
		}

		// Get next request
		req := paginator.NextRequest()
		if req == nil {
			break
		}

		stats.Pages++
		pageNum := stats.Pages

		log.Printf("----------------------------------------")
		log.Printf("Fetching Page %d...", pageNum)
		log.Printf("----------------------------------------")
		log.Printf("Request: isFirstPage=%d, lastArticleId=%d, lastIssueTime=%q",
			req.IsFirstPage, req.LastArticleID, req.LastIssueTime)

		// Fetch article list from API
		resp, err := fetchArticleList(client, cfg.BaseURL, req)
		if err != nil {
			log.Printf("ERROR: Failed to fetch page %d: %v", pageNum, err)
			stats.Errors++
			continue
		}

		if !resp.HasData() {
			log.Printf("Page %d: No more articles", pageNum)
			break
		}

		log.Printf("Page %d: Fetched %d articles", pageNum, len(resp.Data))

		// Show article titles
		for i, article := range resp.Data {
			log.Printf("  [%d] %s", i+1, article.Title)
		}

		// Process articles
		pageStats := processArticles(ctx, resp.Data, classID, scraper, repo, cfg)

		stats.mu.Lock()
		stats.Saved += pageStats.Saved
		stats.Skipped += pageStats.Skipped
		stats.Errors += pageStats.Errors
		stats.mu.Unlock()

		log.Printf("Page %d results: Saved=%d, Skipped=%d, Errors=%d",
			pageNum, pageStats.Saved, pageStats.Skipped, pageStats.Errors)

		// Update paginator for next page
		paginator.Update(resp)

		// Check if we've reached max pages
		if stats.Pages >= maxPages {
			log.Printf("Reached max pages limit (%d)", maxPages)
			break
		}

		// Random delay before next page
		if paginator.HasMore() {
			delay := utils.RandomDelay(cfg.MinDelay, cfg.MaxDelay)
			log.Printf("Waiting %v before next page...", delay)
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return stats
			}
		}
	}

	return stats
}

// fetchArticleList fetches the article list from the API
func fetchArticleList(client *crawler.Client, baseURL string, req *models.ArticleListRequest) (*models.ArticleListResponse, error) {
	log.Printf("POST %s", baseURL)
	log.Printf("Payload: %+v", req)

	resp, err := client.PostJSON(baseURL, req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch article list: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	log.Printf("Response status: %d", resp.StatusCode)
	log.Printf("Response body (first 500 chars): %s", string(body[:min(500, len(body))]))

	// Parse the wrapped response structure
	var apiWrapper models.ArticleListResponseWrapper
	if err := json.Unmarshal(body, &apiWrapper); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Extract the actual data
	apiResp := models.ArticleListResponse{Data: apiWrapper.D.Data}

	return &apiResp, nil
}

// processArticles processes a list of articles
func processArticles(
	ctx context.Context,
	articles []models.ArticleListItem,
	classID string,
	scraper *crawler.Scraper,
	repo repository.Repository,
	cfg *config.Config,
) *Stats {
	stats := &Stats{}

	for i, article := range articles {
		select {
		case <-ctx.Done():
			return stats
		default:
		}

		log.Printf("[%d/%d] Processing: %s", i+1, len(articles), article.Title)

		// Check if already exists
		exists, err := repo.Exists(article.Title)
		if err == nil && exists {
			log.Printf("  -> Skipping (already exists)")
			stats.Skipped++
			continue
		}

		// Fetch article details
		log.Printf("  -> Fetching from: %s", article.LinkURL)
		fullArticle, err := scraper.FetchArticle(article.LinkURL, classID)
		if err != nil {
			log.Printf("  -> ERROR: %v", err)
			stats.Errors++
			continue
		}

		// Save to repository
		if err := repo.Save(fullArticle); err != nil {
			log.Printf("  -> ERROR saving: %v", err)
			stats.Errors++
			continue
		}

		log.Printf("  -> Saved successfully")
		stats.Saved++

		// Small delay between articles
		time.Sleep(1 * time.Second)
	}

	return stats
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
