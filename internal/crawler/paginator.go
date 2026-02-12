package crawler

import (
	"github.com/wtlhs/CarSpider/internal/models"
)

// Paginator handles pagination logic for the article list API
type Paginator struct {
	classID       string
	currentPage   int
	hasMore       bool
	lastArticleID int64
	lastIssueTime string
}

// NewPaginator creates a new paginator for the specified class ID
func NewPaginator(classID string) *Paginator {
	return &Paginator{
		classID:       classID,
		currentPage:   0,
		hasMore:       true,
		lastArticleID: 0,
		lastIssueTime: "",
	}
}

// NextRequest returns the next request to send
func (p *Paginator) NextRequest() *models.ArticleListRequest {
	if !p.hasMore {
		return nil
	}

	if p.currentPage == 0 {
		// First page
		p.currentPage = 1
		return models.NewFirstPageRequest(p.classID)
	}

	// Next page
	p.currentPage++
	return models.NewNextPageRequest(p.classID, p.lastArticleID, p.lastIssueTime)
}

// Update updates the paginator state from the API response
func (p *Paginator) Update(resp *models.ArticleListResponse) {
	if !resp.HasData() {
		p.hasMore = false
		return
	}

	// Get last article for next page request
	lastArticle := resp.GetLastArticle()
	if lastArticle != nil {
		p.lastArticleID = lastArticle.ArticleID
		p.lastIssueTime = lastArticle.IssueTime
		p.hasMore = true
	}
}

// HasMore returns true if there are more pages to fetch
func (p *Paginator) HasMore() bool {
	return p.hasMore
}

// GetCurrentPage returns the current page number
func (p *Paginator) GetCurrentPage() int {
	return p.currentPage
}

// GetClassID returns the class ID
func (p *Paginator) GetClassID() string {
	return p.classID
}

// Reset resets the paginator to initial state
func (p *Paginator) Reset() {
	p.currentPage = 0
	p.hasMore = true
	p.lastArticleID = 0
	p.lastIssueTime = ""
}
