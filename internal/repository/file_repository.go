package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wtlhs/CarSpider/internal/models"
	"github.com/wtlhs/CarSpider/pkg/utils"
)

// FileRepository implements Repository for file system storage
type FileRepository struct {
	outputDir string
	overwrite bool
	mu        sync.Mutex
}

// NewFileRepository creates a new file repository
func NewFileRepository(outputDir string, overwrite bool) (*FileRepository, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	return &FileRepository{
		outputDir: outputDir,
		overwrite: overwrite,
	}, nil
}

// Save saves an article to a text file in a date-based subfolder
func (r *FileRepository) Save(article *models.Article) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Create date-based subfolder path (YYYY-MM-DD format)
	dateFolder := article.PublishTime.Format("2006-01-02")
	dateDir := filepath.Join(r.outputDir, dateFolder)

	// Create date directory if it doesn't exist
	if err := os.MkdirAll(dateDir, 0755); err != nil {
		return fmt.Errorf("failed to create date directory: %w", err)
	}

	// Check if article already exists in the date folder
	if !r.overwrite {
		exists, err := r.ExistsInDir(article.Title, dateDir)
		if err != nil {
			return fmt.Errorf("failed to check if article exists: %w", err)
		}
		if exists {
			return nil // Skip existing article
		}
	}

	// Generate filename
	filename := utils.SanitizeFilename(article.Title)
	filepath := filepath.Join(dateDir, filename+".txt")

	// Prepare file content
	content := r.formatArticle(article)

	// Write to file
	if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Exists checks if an article file already exists in the base directory
func (r *FileRepository) Exists(title string) (bool, error) {
	filename := utils.SanitizeFilename(title)
	filepath := filepath.Join(r.outputDir, filename+".txt")

	_, err := os.Stat(filepath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// ExistsInDir checks if an article file already exists in a specific directory
func (r *FileRepository) ExistsInDir(title string, dir string) (bool, error) {
	filename := utils.SanitizeFilename(title)
	filepath := filepath.Join(dir, filename+".txt")

	_, err := os.Stat(filepath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// List returns all saved article titles
func (r *FileRepository) List() ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	entries, err := os.ReadDir(r.outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	var titles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.HasSuffix(name, ".txt") {
			// Remove .txt extension
			title := strings.TrimSuffix(name, ".txt")
			titles = append(titles, title)
		}
	}

	return titles, nil
}

// formatArticle formats an article for file storage
func (r *FileRepository) formatArticle(article *models.Article) string {
	var sb strings.Builder

	// Add title
	sb.WriteString(article.Title)
	sb.WriteString("\n\n")

	// Add content
	sb.WriteString(article.Content)
	sb.WriteString("\n")

	// Add metadata
	sb.WriteString("\n---\n")
	sb.WriteString("URL: ")
	sb.WriteString(article.URL)
	sb.WriteString("\n")
	sb.WriteString("ClassID: ")
	sb.WriteString(article.ClassID)
	sb.WriteString("\n")
	sb.WriteString("PublishTime: ")
	sb.WriteString(article.PublishTime.Format("2006-01-02 15:04:05"))
	sb.WriteString("\n")

	return sb.String()
}
