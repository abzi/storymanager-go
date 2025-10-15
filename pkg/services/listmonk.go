package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"storysammler/pkg/models"
)

// ListmonkService handles all API communications with Listmonk
type ListmonkService struct {
	BaseURL  string
	Username string
	APIToken string
	client   *http.Client
}

// NewListmonkService creates a new ListmonkService instance
func NewListmonkService(baseURL, username, apiToken string) *ListmonkService {
	return &ListmonkService{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Username: username,
		APIToken: apiToken,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ListmonkResponse represents a standard Listmonk API response
type ListmonkResponse struct {
	Data interface{} `json:"data"`
}

// makeRequest makes an HTTP request to the Listmonk API
func (l *ListmonkService) makeRequest(method, endpoint string, data interface{}) (map[string]interface{}, error) {
	url := l.BaseURL + endpoint

	var body io.Reader
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal data: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(l.Username, l.APIToken)
	req.Header.Set("Content-Type", "application/json;charset=utf-8")

	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errorResp map[string]interface{}
		if err := json.Unmarshal(responseBody, &errorResp); err == nil {
			if msg, ok := errorResp["message"].(string); ok {
				return nil, fmt.Errorf("HTTP error %d: %s", resp.StatusCode, msg)
			}
		}
		return nil, fmt.Errorf("HTTP error %d: %s", resp.StatusCode, resp.Status)
	}

	var result ListmonkResponse
	if err := json.Unmarshal(responseBody, &result); err != nil {
		// Some endpoints might return data directly
		var directResult map[string]interface{}
		if err := json.Unmarshal(responseBody, &directResult); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		return directResult, nil
	}

	if dataMap, ok := result.Data.(map[string]interface{}); ok {
		return dataMap, nil
	}

	return map[string]interface{}{"data": result.Data}, nil
}

// TestConnection tests the connection to Listmonk
func (l *ListmonkService) TestConnection() error {
	_, err := l.makeRequest("GET", "/api/lists", nil)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	return nil
}

// GetLists retrieves all mailing lists
func (l *ListmonkService) GetLists() (interface{}, error) {
	return l.makeRequest("GET", "/api/lists", nil)
}

// GetTemplates retrieves all campaign templates
func (l *ListmonkService) GetTemplates() (interface{}, error) {
	return l.makeRequest("GET", "/api/templates", nil)
}

// CampaignData represents the data needed to create a campaign
type CampaignData struct {
	Name        string   `json:"name"`
	Subject     string   `json:"subject"`
	Lists       []int    `json:"lists"`
	FromEmail   string   `json:"from_email"`
	ContentType string   `json:"content_type"`
	Messenger   string   `json:"messenger"`
	Type        string   `json:"type"`
	Tags        []string `json:"tags"`
	TemplateID  *int     `json:"template_id,omitempty"`
	Body        string   `json:"body,omitempty"`
}

// CreateCampaign creates a new campaign in Listmonk
func (l *ListmonkService) CreateCampaign(name, subject string, lists []int, fromEmail, body string, templateID *int, contentType string, tags []string) (map[string]interface{}, error) {
	campaign := CampaignData{
		Name:        name,
		Subject:     subject,
		Lists:       lists,
		FromEmail:   fromEmail,
		ContentType: contentType,
		Messenger:   "email",
		Type:        "regular",
		Tags:        tags,
		Body:        body,
		TemplateID:  templateID,
	}

	return l.makeRequest("POST", "/api/campaigns", campaign)
}

// UpdateCampaignStatus updates the status of a campaign
func (l *ListmonkService) UpdateCampaignStatus(campaignID int, status string) error {
	data := map[string]string{"status": status}
	_, err := l.makeRequest("PUT", fmt.Sprintf("/api/campaigns/%d/status", campaignID), data)
	return err
}

// StartCampaign starts a campaign (sets status to running)
func (l *ListmonkService) StartCampaign(campaignID int) error {
	return l.UpdateCampaignStatus(campaignID, "running")
}

// PauseCampaign pauses a running campaign
func (l *ListmonkService) PauseCampaign(campaignID int) error {
	return l.UpdateCampaignStatus(campaignID, "paused")
}

// CancelCampaign cancels a campaign
func (l *ListmonkService) CancelCampaign(campaignID int) error {
	return l.UpdateCampaignStatus(campaignID, "cancelled")
}

// GetCampaign retrieves a specific campaign
func (l *ListmonkService) GetCampaign(campaignID int) (map[string]interface{}, error) {
	return l.makeRequest("GET", fmt.Sprintf("/api/campaigns/%d", campaignID), nil)
}

// GetCampaigns retrieves all campaigns
func (l *ListmonkService) GetCampaigns() (interface{}, error) {
	return l.makeRequest("GET", "/api/campaigns", nil)
}

// CompileStoriesToHTML compiles stories into HTML format for newsletter
func CompileStoriesToHTML(stories []models.Story) string {
	var htmlParts []string

	for _, story := range stories {
		authorHTML := ""
		if story.Author != "" {
			authorHTML = fmt.Sprintf(`<p class="author">By %s</p>`, story.Author)
		}

		summaryHTML := ""
		if story.Summary != "" {
			summaryHTML = fmt.Sprintf(`<p class="summary">%s</p>`, story.Summary)
		}

		sourceHTML := ""
		if story.URL != "" {
			sourceHTML = fmt.Sprintf(`<p class="source"><a href="%s">Read original article</a></p>`, story.URL)
		}

		storyHTML := fmt.Sprintf(`
			<div class="story">
				<h2>%s</h2>
				%s
				%s
				<p>%s</p>
				%s
			</div>
			<hr>
		`, story.Title, authorHTML, summaryHTML, story.Content, sourceHTML)

		htmlParts = append(htmlParts, storyHTML)
	}

	return strings.Join(htmlParts, "\n")
}
