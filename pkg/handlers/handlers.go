package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"storysammler/pkg/database"
	"storysammler/pkg/models"
	"storysammler/pkg/services"

	"github.com/gorilla/mux"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	Extractor *services.StoryExtractor
}

// NewHandler creates a new Handler instance
func NewHandler() *Handler {
	return &Handler{
		Extractor: services.NewStoryExtractor(),
	}
}

// Response structures
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type StoryResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message,omitempty"`
	Error   string        `json:"error,omitempty"`
	Story   *models.Story `json:"story,omitempty"`
}

type StoriesResponse struct {
	Success bool            `json:"success"`
	Stories []models.Story  `json:"stories,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// JSON helper functions
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, Response{Success: false, Error: message})
}

func sendSuccess(w http.ResponseWriter, status int, message string, data interface{}) {
	sendJSON(w, status, Response{Success: true, Message: message, Data: data})
}

// SubmitStory handles story submission
func (h *Handler) SubmitStory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL      string `json:"url"`
		Keywords string `json:"keywords"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.URL == "" {
		sendError(w, http.StatusBadRequest, "URL is required")
		return
	}

	// Check if story already exists
	var existingStory models.Story
	if err := database.DB.Where("url = ?", req.URL).First(&existingStory).Error; err == nil {
		sendJSON(w, http.StatusConflict, Response{
			Success: false,
			Error:   "Story already exists",
			Data:    map[string]uint{"story_id": existingStory.ID},
		})
		return
	}

	// Extract story content
	extracted := h.Extractor.Extract(req.URL)
	if !extracted.Success {
		sendError(w, http.StatusInternalServerError, extracted.Error)
		return
	}

	// Create new story
	story := models.Story{
		URL:           req.URL,
		Title:         extracted.Title,
		Author:        extracted.Author,
		Content:       extracted.Content,
		Summary:       extracted.Summary,
		Keywords:      req.Keywords,
		VersionNumber: 1,
	}

	if extracted.PublishDate != nil {
		story.PublishDate = sql.NullTime{Time: *extracted.PublishDate, Valid: true}
	}

	if err := database.DB.Create(&story).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save story: %v", err))
		return
	}

	sendJSON(w, http.StatusCreated, StoryResponse{
		Success: true,
		Message: "Story added successfully",
		Story:   &story,
	})
}

// GetStories handles retrieving all stories with optional search
func (h *Handler) GetStories(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("search")

	var stories []models.Story
	query := database.DB.Order("created_at DESC")

	if searchQuery != "" {
		query = query.Where("keywords LIKE ? OR title LIKE ?",
			"%"+searchQuery+"%", "%"+searchQuery+"%")
	}

	if err := query.Find(&stories).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to fetch stories: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, StoriesResponse{
		Success: true,
		Stories: stories,
	})
}

// GetStory handles retrieving a single story
func (h *Handler) GetStory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}

	var story models.Story
	if err := database.DB.First(&story, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Story not found")
		return
	}

	sendJSON(w, http.StatusOK, StoryResponse{
		Success: true,
		Story:   &story,
	})
}

// EditStory handles story editing and version management
func (h *Handler) EditStory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}

	var story models.Story
	if err := database.DB.First(&story, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Story not found")
		return
	}

	var req struct {
		Title    *string `json:"title"`
		Author   *string `json:"author"`
		Content  *string `json:"content"`
		Summary  *string `json:"summary"`
		Keywords *string `json:"keywords"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create version snapshot before editing
	version, err := story.CreateVersion(database.DB)
	if err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create version: %v", err))
		return
	}

	if err := database.DB.Create(version).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save version: %v", err))
		return
	}

	// Update story fields
	if req.Title != nil {
		story.Title = *req.Title
	}
	if req.Author != nil {
		story.Author = *req.Author
	}
	if req.Content != nil {
		story.Content = *req.Content
	}
	if req.Summary != nil {
		story.Summary = *req.Summary
	}
	if req.Keywords != nil {
		story.Keywords = *req.Keywords
	}

	story.VersionNumber++
	story.UpdatedAt = time.Now()

	if err := database.DB.Save(&story).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update story: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, StoryResponse{
		Success: true,
		Message: "Story updated successfully",
		Story:   &story,
	})
}

// GetStoryVersions handles retrieving version history
func (h *Handler) GetStoryVersions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}

	var story models.Story
	if err := database.DB.First(&story, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Story not found")
		return
	}

	var versions []models.StoryVersion
	if err := database.DB.Where("story_id = ?", id).Order("version_number DESC").Find(&versions).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to fetch versions: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":         true,
		"current_version": story.VersionNumber,
		"versions":        versions,
	})
}

// RevertStory handles reverting to a previous version
func (h *Handler) RevertStory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}

	versionNum, err := strconv.Atoi(vars["version"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid version number")
		return
	}

	var story models.Story
	if err := database.DB.First(&story, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Story not found")
		return
	}

	var version models.StoryVersion
	if err := database.DB.Where("story_id = ? AND version_number = ?", id, versionNum).First(&version).Error; err != nil {
		sendError(w, http.StatusNotFound, "Version not found")
		return
	}

	// Create snapshot of current state
	currentVersion, err := story.CreateVersion(database.DB)
	if err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create version: %v", err))
		return
	}

	if err := database.DB.Create(currentVersion).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save version: %v", err))
		return
	}

	// Revert to selected version
	story.Title = version.Title
	story.Author = version.Author
	story.Content = version.Content
	story.Summary = version.Summary
	story.Keywords = version.Keywords
	story.VersionNumber++
	story.UpdatedAt = time.Now()

	if err := database.DB.Save(&story).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to revert story: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, StoryResponse{
		Success: true,
		Message: fmt.Sprintf("Story reverted to version %d", versionNum),
		Story:   &story,
	})
}

// DeleteStory handles story deletion
func (h *Handler) DeleteStory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid story ID")
		return
	}

	var story models.Story
	if err := database.DB.First(&story, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Story not found")
		return
	}

	if err := database.DB.Delete(&story).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete story: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Story deleted successfully",
	})
}

// getListmonkService is a helper to get Listmonk service instance
func getListmonkService() (*services.ListmonkService, error) {
	var config models.ListmonkConfig
	if err := database.DB.First(&config).Error; err != nil {
		return nil, fmt.Errorf("Listmonk not configured")
	}
	return services.NewListmonkService(config.ListmonkURL, config.APIUsername, config.APIToken), nil
}

// GetListmonkConfig handles retrieving Listmonk configuration
func (h *Handler) GetListmonkConfig(w http.ResponseWriter, r *http.Request) {
	var config models.ListmonkConfig
	if err := database.DB.First(&config).Error; err != nil {
		sendError(w, http.StatusNotFound, "Listmonk not configured")
		return
	}

	sendSuccess(w, http.StatusOK, "", map[string]interface{}{"config": config})
}

// SaveListmonkConfig handles saving Listmonk configuration
func (h *Handler) SaveListmonkConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ListmonkURL       string `json:"listmonk_url"`
		APIUsername       string `json:"api_username"`
		APIToken          string `json:"api_token"`
		DefaultListID     *int   `json:"default_list_id"`
		DefaultTemplateID *int   `json:"default_template_id"`
		DefaultFromEmail  string `json:"default_from_email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.ListmonkURL == "" || req.APIUsername == "" || req.APIToken == "" {
		sendError(w, http.StatusBadRequest, "Missing required fields")
		return
	}

	// Test connection
	testService := services.NewListmonkService(req.ListmonkURL, req.APIUsername, req.APIToken)
	if err := testService.TestConnection(); err != nil {
		sendError(w, http.StatusBadRequest, fmt.Sprintf("Connection test failed: %v", err))
		return
	}

	// Update or create configuration
	var config models.ListmonkConfig
	err := database.DB.First(&config).Error

	if err == nil {
		// Update existing
		config.ListmonkURL = req.ListmonkURL
		config.APIUsername = req.APIUsername
		config.APIToken = req.APIToken
		config.DefaultListID = req.DefaultListID
		config.DefaultTemplateID = req.DefaultTemplateID
		config.DefaultFromEmail = req.DefaultFromEmail
		config.UpdatedAt = time.Now()
	} else {
		// Create new
		config = models.ListmonkConfig{
			ListmonkURL:       req.ListmonkURL,
			APIUsername:       req.APIUsername,
			APIToken:          req.APIToken,
			DefaultListID:     req.DefaultListID,
			DefaultTemplateID: req.DefaultTemplateID,
			DefaultFromEmail:  req.DefaultFromEmail,
		}
	}

	if err := database.DB.Save(&config).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save configuration: %v", err))
		return
	}

	sendSuccess(w, http.StatusOK, "Configuration saved successfully", map[string]interface{}{"config": config})
}

// TestListmonkConnection handles testing Listmonk connection
func (h *Handler) TestListmonkConnection(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := service.TestConnection(); err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Connection test failed: %v", err))
		return
	}

	sendSuccess(w, http.StatusOK, "Connection successful", nil)
}

// GetListmonkLists handles retrieving mailing lists
func (h *Handler) GetListmonkLists(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	lists, err := service.GetLists()
	if err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get lists: %v", err))
		return
	}

	sendSuccess(w, http.StatusOK, "", lists)
}

// GetListmonkTemplates handles retrieving templates
func (h *Handler) GetListmonkTemplates(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	templates, err := service.GetTemplates()
	if err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get templates: %v", err))
		return
	}

	sendSuccess(w, http.StatusOK, "", templates)
}

// CreateNewsletter handles creating a newsletter campaign
func (h *Handler) CreateNewsletter(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req struct {
		Name        string   `json:"name"`
		Subject     string   `json:"subject"`
		StoryIDs    []uint   `json:"story_ids"`
		ListID      *int     `json:"list_id"`
		TemplateID  *int     `json:"template_id"`
		FromEmail   string   `json:"from_email"`
		ContentType string   `json:"content_type"`
		Tags        []string `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.Name == "" || req.Subject == "" || len(req.StoryIDs) == 0 {
		sendError(w, http.StatusBadRequest, "Missing required fields")
		return
	}

	// Get configuration for defaults
	var config models.ListmonkConfig
	database.DB.First(&config)

	// Get stories
	var stories []models.Story
	if err := database.DB.Where("id IN ?", req.StoryIDs).Find(&stories).Error; err != nil || len(stories) == 0 {
		sendError(w, http.StatusBadRequest, "No valid stories found")
		return
	}

	// Compile stories to HTML
	htmlContent := services.CompileStoriesToHTML(stories)

	// Get parameters with defaults
	listID := req.ListID
	if listID == nil {
		listID = config.DefaultListID
	}
	templateID := req.TemplateID
	if templateID == nil {
		templateID = config.DefaultTemplateID
	}
	fromEmail := req.FromEmail
	if fromEmail == "" {
		fromEmail = config.DefaultFromEmail
	}

	if listID == nil {
		sendError(w, http.StatusBadRequest, "Mailing list ID is required")
		return
	}
	if fromEmail == "" {
		sendError(w, http.StatusBadRequest, "From email is required")
		return
	}

	contentType := req.ContentType
	if contentType == "" {
		contentType = "richtext"
	}

	tags := req.Tags
	if len(tags) == 0 {
		tags = []string{"story-manager"}
	}

	// Create campaign in Listmonk
	campaignData, err := service.CreateCampaign(
		req.Name,
		req.Subject,
		[]int{*listID},
		fromEmail,
		htmlContent,
		templateID,
		contentType,
		tags,
	)
	if err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create campaign: %v", err))
		return
	}

	// Extract campaign ID
	var campaignID *int
	if id, ok := campaignData["id"].(float64); ok {
		intID := int(id)
		campaignID = &intID
	}

	// Save newsletter record
	newsletter := models.Newsletter{
		Name:               req.Name,
		Subject:            req.Subject,
		ListmonkCampaignID: campaignID,
		ListmonkListID:     listID,
		TemplateID:         templateID,
		Status:             "draft",
		FromEmail:          fromEmail,
		ContentType:        contentType,
		Stories:            make([]*models.Story, len(stories)),
	}

	for i := range stories {
		newsletter.Stories[i] = &stories[i]
	}

	if err := database.DB.Create(&newsletter).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save newsletter: %v", err))
		return
	}

	// Load stories for response
	database.DB.Model(&newsletter).Association("Stories").Find(&newsletter.Stories)

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"success":           true,
		"message":           "Newsletter created successfully",
		"newsletter":        newsletter,
		"listmonk_campaign": campaignData,
	})
}

// SendNewsletter handles sending a newsletter
func (h *Handler) SendNewsletter(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid newsletter ID")
		return
	}

	var newsletter models.Newsletter
	if err := database.DB.First(&newsletter, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Newsletter not found")
		return
	}

	if newsletter.ListmonkCampaignID == nil {
		sendError(w, http.StatusBadRequest, "Newsletter has no associated Listmonk campaign")
		return
	}

	if err := service.StartCampaign(*newsletter.ListmonkCampaignID); err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to start campaign: %v", err))
		return
	}

	newsletter.Status = "running"
	newsletter.SentAt = sql.NullTime{Time: time.Now(), Valid: true}
	database.DB.Save(&newsletter)

	// Load stories for response
	database.DB.Model(&newsletter).Association("Stories").Find(&newsletter.Stories)

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "Newsletter sent successfully",
		"newsletter": newsletter,
	})
}

// GetNewsletters handles retrieving all newsletters
func (h *Handler) GetNewsletters(w http.ResponseWriter, r *http.Request) {
	var newsletters []models.Newsletter
	if err := database.DB.Preload("Stories").Order("created_at DESC").Find(&newsletters).Error; err != nil {
		sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to fetch newsletters: %v", err))
		return
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"newsletters": newsletters,
	})
}

// GetNewsletter handles retrieving a specific newsletter
func (h *Handler) GetNewsletter(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid newsletter ID")
		return
	}

	var newsletter models.Newsletter
	if err := database.DB.Preload("Stories").First(&newsletter, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Newsletter not found")
		return
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"newsletter": newsletter,
	})
}

// UpdateNewsletterStatus handles updating newsletter status
func (h *Handler) UpdateNewsletterStatus(w http.ResponseWriter, r *http.Request) {
	service, err := getListmonkService()
	if err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid newsletter ID")
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Status == "" {
		sendError(w, http.StatusBadRequest, "Status is required")
		return
	}

	var newsletter models.Newsletter
	if err := database.DB.First(&newsletter, id).Error; err != nil {
		sendError(w, http.StatusNotFound, "Newsletter not found")
		return
	}

	// Update status in Listmonk
	if newsletter.ListmonkCampaignID != nil {
		if err := service.UpdateCampaignStatus(*newsletter.ListmonkCampaignID, req.Status); err != nil {
			sendError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update campaign status: %v", err))
			return
		}
	}

	// Update local status
	newsletter.Status = req.Status
	database.DB.Save(&newsletter)

	// Load stories for response
	database.DB.Model(&newsletter).Association("Stories").Find(&newsletter.Stories)

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    "Status updated successfully",
		"newsletter": newsletter,
	})
}

// NewsletterView renders the newsletter page
func (h *Handler) NewsletterView(w http.ResponseWriter, r *http.Request) {
	// Get story IDs from query parameters
	storyIDsStr := r.URL.Query()["ids"]

	var stories []models.Story
	if len(storyIDsStr) > 0 {
		var storyIDs []uint
		for _, idStr := range storyIDsStr {
			if id, err := strconv.Atoi(idStr); err == nil {
				storyIDs = append(storyIDs, uint(id))
			}
		}
		if len(storyIDs) > 0 {
			database.DB.Where("id IN ?", storyIDs).Order("created_at DESC").Find(&stories)
		}
	} else {
		database.DB.Order("created_at DESC").Find(&stories)
	}

	// This would normally render a template
	// For now, we'll just send JSON
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"stories": stories,
		"now":     time.Now(),
	})
}
