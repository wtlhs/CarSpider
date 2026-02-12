package models

// ArticleListResponseWrapper represents the wrapper response from the API
type ArticleListResponseWrapper struct {
	D ArticleListResponseData `json:"d"`
}

// ArticleListResponseData represents the inner data structure
type ArticleListResponseData struct {
	Type string              `json:"__type"`
	Data []ArticleListItem   `json:"Data"`
}

// ArticleListResponse represents the response from the article list API
type ArticleListResponse struct {
	Data []ArticleListItem `json:"Data"`
}

// ArticleListItem represents a single article in the list response
type ArticleListItem struct {
	Title     string `json:"Title"`
	LinkURL   string `json:"LinkUrl"`
	ArticleID int64  `json:"ArticleId"`
	IssueTime string `json:"IssueTime"`
}

// ToArticleRef converts an ArticleListItem to ArticleRef
func (a *ArticleListItem) ToArticleRef() ArticleRef {
	return ArticleRef{
		Title:     a.Title,
		LinkURL:   a.LinkURL,
		ArticleID: a.ArticleID,
		IssueTime: a.IssueTime,
	}
}

// HasData checks if the response contains any data
func (r *ArticleListResponse) HasData() bool {
	return len(r.Data) > 0
}

// GetLastArticle returns the last article in the list (for pagination)
func (r *ArticleListResponse) GetLastArticle() *ArticleListItem {
	if !r.HasData() {
		return nil
	}
	return &r.Data[len(r.Data)-1]
}
