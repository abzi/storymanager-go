package services

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-shiori/go-readability"
)

// StoryExtractor handles story extraction from URLs
type StoryExtractor struct {
	client *http.Client
}

// NewStoryExtractor creates a new StoryExtractor instance
func NewStoryExtractor() *StoryExtractor {
	return &StoryExtractor{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ExtractedData represents extracted story information
type ExtractedData struct {
	Title       string
	Author      string
	Content     string
	Summary     string
	PublishDate *time.Time
	Success     bool
	Error       string
}

// Extract extracts story content from a URL
func (e *StoryExtractor) Extract(url string) *ExtractedData {
	// Create request with custom headers
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return &ExtractedData{
			Success: false,
			Error:   fmt.Sprintf("Failed to create request: %v", err),
		}
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	// Fetch the URL
	resp, err := e.client.Do(req)
	if err != nil {
		return &ExtractedData{
			Success: false,
			Error:   fmt.Sprintf("Failed to fetch URL: %v", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &ExtractedData{
			Success: false,
			Error:   fmt.Sprintf("HTTP error: %d %s", resp.StatusCode, resp.Status),
		}
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ExtractedData{
			Success: false,
			Error:   fmt.Sprintf("Failed to read response: %v", err),
		}
	}

	// Try primary extraction with go-readability
	article, err := readability.FromReader(strings.NewReader(string(body)), nil)
	if err == nil && article.Title != "" {
		summary := article.Excerpt
		if summary == "" && len(article.TextContent) > 500 {
			summary = article.TextContent[:500] + "..."
		} else if summary == "" {
			summary = article.TextContent
		}

		return &ExtractedData{
			Title:   article.Title,
			Author:  article.Byline,
			Content: article.TextContent,
			Summary: summary,
			Success: true,
		}
	}

	// Fallback to BeautifulSoup-style extraction
	return e.extractWithGoQuery(string(body), url)
}

// extractWithGoQuery is a fallback extraction method using goquery
func (e *StoryExtractor) extractWithGoQuery(html, url string) *ExtractedData {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return &ExtractedData{
			Success: false,
			Error:   fmt.Sprintf("Failed to parse HTML: %v", err),
		}
	}

	// Extract title
	title := doc.Find("title").First().Text()
	if title == "" {
		title = doc.Find("h1").First().Text()
	}
	if title == "" {
		title = url
	}
	title = strings.TrimSpace(title)

	// Extract author
	author := ""
	if meta := doc.Find("meta[name='author']").First(); meta.Length() > 0 {
		author, _ = meta.Attr("content")
	}

	// Extract main content
	content := ""

	// Try article or main tags first
	doc.Find("article, main").Each(func(i int, s *goquery.Selection) {
		if content != "" {
			content += "\n\n"
		}
		content += s.Text()
	})

	// Fallback to paragraphs
	if content == "" {
		doc.Find("p").Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if len(text) > 50 {
				if content != "" {
					content += "\n\n"
				}
				content += text
			}
		})
	}

	content = strings.TrimSpace(content)

	// Generate summary
	summary := content
	if len(content) > 500 {
		summary = content[:500] + "..."
	}

	return &ExtractedData{
		Title:   title,
		Author:  author,
		Content: content,
		Summary: summary,
		Success: true,
	}
}
