package repository

import (
	"github.com/wtlhs/CarSpider/internal/models"
)

// Repository defines the interface for article storage
type Repository interface {
	// Save saves an article to storage
	Save(article *models.Article) error

	// Exists checks if an article already exists
	Exists(title string) (bool, error)

	// List returns all saved article titles
	List() ([]string, error)
}
