package crawler

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/wtlhs/CarSpider/internal/models"
	"golang.org/x/net/html"
)

// Scraper extracts article content from HTML
type Scraper struct {
	client *Client
}

// NewScraper creates a new article scraper
func NewScraper(client *Client) *Scraper {
	return &Scraper{
		client: client,
	}
}

// FetchArticle fetches and parses an article from the given URL
func (s *Scraper) FetchArticle(url string, classID string) (*models.Article, error) {
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch article: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	htmlContent := string(body)

	// Extract title
	title, err := s.extractTitle(htmlContent)
	if err != nil {
		return nil, fmt.Errorf("failed to extract title: %w", err)
	}

	// Extract content
	content, err := s.extractContent(htmlContent)
	if err != nil {
		return nil, fmt.Errorf("failed to extract content: %w", err)
	}

	// Extract publish time
	publishTime, err := s.extractPublishTime(htmlContent)
	if err != nil {
		return nil, fmt.Errorf("failed to extract publish time: %w", err)
	}

	return &models.Article{
		Title:       title,
		Content:     content,
		URL:         url,
		ClassID:     classID,
		PublishTime: publishTime,
	}, nil
}

// extractTitle extracts the article title from HTML
func (s *Scraper) extractTitle(htmlContent string) (string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", err
	}

	var title string
	var findTitle func(*html.Node)
	findTitle = func(n *html.Node) {
		if title != "" {
			return // Already found
		}

		// Look for b or h1 tag with class="detailTitle"
		if n.Type == html.ElementNode && (n.Data == "b" || n.Data == "h1") {
			// Check for class="detailTitle"
			hasClass := false
			for _, attr := range n.Attr {
				if attr.Key == "class" && strings.Contains(attr.Val, "detailTitle") {
					hasClass = true
					break
				}
			}

			if hasClass {
				// Extract text content
				title = extractText(n)
				return
			}
		}

		// Recursively search children
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findTitle(c)
			if title != "" {
				return
			}
		}
	}

	findTitle(doc)

	if title == "" {
		return "", fmt.Errorf("title not found (b.detailTitle or h1.detailTitle)")
	}

	// Clean up title
	title = strings.TrimSpace(title)
	title = cleanWhitespace(title)

	return title, nil
}

// extractContent extracts the article content from HTML
func (s *Scraper) extractContent(htmlContent string) (string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", err
	}

	var contentNode *html.Node
	var findContent func(*html.Node)
	findContent = func(n *html.Node) {
		if contentNode != nil {
			return // Already found
		}

		if n.Type == html.ElementNode && n.Data == "div" {
			// Check for class="deContent"
			for _, attr := range n.Attr {
				if attr.Key == "class" && strings.Contains(attr.Val, "deContent") {
					contentNode = n
					return
				}
			}
		}

		// Recursively search children
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findContent(c)
			if contentNode != nil {
				return
			}
		}
	}

	findContent(doc)

	if contentNode == nil {
		return "", fmt.Errorf("content not found (div.deContent)")
	}

	// Extract paragraphs and join with blank lines
	paragraphs := s.extractParagraphs(contentNode)
	content := strings.Join(paragraphs, "\n\n")
	content = cleanWhitespace(content)

	return content, nil
}

// extractParagraphs extracts text paragraphs from a node
func (s *Scraper) extractParagraphs(n *html.Node) []string {
	var paragraphs []string

	var extract func(*html.Node)
	extract = func(node *html.Node) {
		switch node.Type {
		case html.TextNode:
			text := strings.TrimSpace(node.Data)
			if text != "" {
				paragraphs = append(paragraphs, text)
			}
		case html.ElementNode:
			// Block elements that create paragraph breaks
			if isBlockElement(node.Data) {
				// Extract content from children
				var childTexts []string
				for c := node.FirstChild; c != nil; c = c.NextSibling {
					text := extractText(c)
					text = strings.TrimSpace(text)
					if text != "" {
						childTexts = append(childTexts, text)
					}
				}
				if len(childTexts) > 0 {
					paragraphs = append(paragraphs, strings.Join(childTexts, " "))
				}
			} else {
				// Recursively process non-block elements
				for c := node.FirstChild; c != nil; c = c.NextSibling {
					extract(c)
				}
			}
		}
	}

	extract(n)

	return paragraphs
}

// extractText extracts all text from a node
func extractText(n *html.Node) string {
	var text strings.Builder

	var extract func(*html.Node)
	extract = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}

	extract(n)
	return text.String()
}

// isBlockElement checks if a tag is a block element
func isBlockElement(tag string) bool {
	blockElements := []string{
		"p", "div", "h1", "h2", "h3", "h4", "h5", "h6",
		"ul", "ol", "li", "table", "tr", "td", "th",
		"br", "hr", "blockquote", "pre", "code",
	}

	for _, elem := range blockElements {
		if tag == elem {
			return true
		}
	}
	return false
}

// cleanWhitespace normalizes whitespace in text
func cleanWhitespace(s string) string {
	// Replace multiple spaces with single space
	spaceRegex := regexp.MustCompile(`\s+`)
	s = spaceRegex.ReplaceAllString(s, " ")

	// Remove leading/trailing whitespace
	s = strings.TrimSpace(s)

	return s
}

// extractPublishTime extracts the article publish time from HTML
func (s *Scraper) extractPublishTime(htmlContent string) (time.Time, error) {
	// Try to find date in format: 2026-02-10 or 2026-2-10
	dateRegex := regexp.MustCompile(`(\d{4})-(\d{1,2})-(\d{1,2})`)
	matches := dateRegex.FindStringSubmatch(htmlContent)

	if len(matches) >= 4 {
		year := matches[1]
		month := matches[2]
		day := matches[3]

		// Parse the date
		dateStr := fmt.Sprintf("%s-%s-%s", year, month, day)
		publishTime, err := time.Parse("2006-1-2", dateStr)
		if err == nil {
			return publishTime, nil
		}
	}

	// Fallback to current time if not found
	return time.Now(), nil
}
