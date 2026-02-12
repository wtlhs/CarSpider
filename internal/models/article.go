package models

import "time"

// Article represents a news article with its content
type Article struct {
	Title       string
	Content     string
	URL         string
	ClassID     string
	PublishTime time.Time
}

// ArticleRef represents a reference to an article from the API list
type ArticleRef struct {
	Title     string
	LinkURL   string
	ArticleID int64
	IssueTime string
}
