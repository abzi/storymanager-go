package handlers

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"time"

	"storysammler/pkg/database"
	"storysammler/pkg/models"
)

// TemplateHandler handles template rendering
type TemplateHandler struct {
	templates *template.Template
}

// NewTemplateHandler creates a new TemplateHandler from filesystem
func NewTemplateHandler(templatePath string) (*TemplateHandler, error) {
	tmpl, err := template.ParseGlob(templatePath + "/*.html")
	if err != nil {
		return nil, err
	}
	return &TemplateHandler{templates: tmpl}, nil
}

// NewTemplateHandlerFromFS creates a new TemplateHandler from embedded FS
func NewTemplateHandlerFromFS(fsys fs.FS) (*TemplateHandler, error) {
	tmpl, err := template.ParseFS(fsys, "*.html")
	if err != nil {
		return nil, err
	}
	return &TemplateHandler{templates: tmpl}, nil
}

// IndexView renders the home page
func (th *TemplateHandler) IndexView(w http.ResponseWriter, r *http.Request) {
	err := th.templates.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// StoriesView renders the stories page
func (th *TemplateHandler) StoriesView(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("search")

	var stories []models.Story
	query := database.DB.Order("created_at DESC")

	if searchQuery != "" {
		query = query.Where("keywords LIKE ? OR title LIKE ?",
			"%"+searchQuery+"%", "%"+searchQuery+"%")
	}

	query.Find(&stories)

	data := map[string]interface{}{
		"stories":      stories,
		"search_query": searchQuery,
	}

	err := th.templates.ExecuteTemplate(w, "stories.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// NewsletterView renders the newsletter page
func (th *TemplateHandler) NewsletterView(w http.ResponseWriter, r *http.Request) {
	storyIDsStr := r.URL.Query()["ids"]

	var stories []models.Story
	if len(storyIDsStr) > 0 {
		var storyIDs []uint
		for _, idStr := range storyIDsStr {
			var id uint
			if _, err := fmt.Sscanf(idStr, "%d", &id); err == nil {
				storyIDs = append(storyIDs, id)
			}
		}
		if len(storyIDs) > 0 {
			database.DB.Where("id IN ?", storyIDs).Order("created_at DESC").Find(&stories)
		}
	} else {
		database.DB.Order("created_at DESC").Find(&stories)
	}

	data := map[string]interface{}{
		"stories": stories,
		"now":     time.Now(),
	}

	err := th.templates.ExecuteTemplate(w, "newsletter.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// SettingsView renders the settings page
func (th *TemplateHandler) SettingsView(w http.ResponseWriter, r *http.Request) {
	err := th.templates.ExecuteTemplate(w, "settings.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
