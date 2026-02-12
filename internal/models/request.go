package models

// ArticleListRequest represents the request payload for fetching article list
type ArticleListRequest struct {
	ClassID       string `json:"classid"`
	IsFirstPage   int    `json:"isFirstPage"`
	LastArticleID int64  `json:"lastArticleId"`
	LastIssueTime string `json:"lastIssueTime"`
}

// NewFirstPageRequest creates a request for the first page of articles
func NewFirstPageRequest(classID string) *ArticleListRequest {
	return &ArticleListRequest{
		ClassID:       classID,
		IsFirstPage:   1,
		LastArticleID: 0,
		LastIssueTime: "",
	}
}

// NewNextPageRequest creates a request for the next page of articles
func NewNextPageRequest(classID string, lastArticleID int64, lastIssueTime string) *ArticleListRequest {
	return &ArticleListRequest{
		ClassID:       classID,
		IsFirstPage:   0,
		LastArticleID: lastArticleID,
		LastIssueTime: lastIssueTime,
	}
}
