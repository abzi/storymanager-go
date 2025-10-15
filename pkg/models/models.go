package models

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Story represents a story extracted from a URL
type Story struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	URL           string         `gorm:"uniqueIndex;size:500;not null" json:"url"`
	Title         string         `gorm:"size:500" json:"title"`
	Author        string         `gorm:"size:200" json:"author"`
	Content       string         `gorm:"type:text" json:"content"`
	Summary       string         `gorm:"type:text" json:"summary"`
	PublishDate   sql.NullTime   `json:"publish_date,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	Keywords      string         `gorm:"size:500" json:"-"` // Stored as comma-separated
	VersionNumber int            `gorm:"default:1" json:"version_number"`
	Versions      []StoryVersion `gorm:"foreignKey:StoryID;constraint:OnDelete:CASCADE" json:"-"`
	Newsletters   []*Newsletter  `gorm:"many2many:newsletter_stories;" json:"-"`
}

// KeywordsList returns keywords as a slice
func (s *Story) KeywordsList() []string {
	if s.Keywords == "" {
		return []string{}
	}
	return strings.Split(s.Keywords, ",")
}

// SetKeywords sets keywords from a slice
func (s *Story) SetKeywords(keywords []string) {
	s.Keywords = strings.Join(keywords, ",")
}

// MarshalJSON customizes JSON serialization
func (s *Story) MarshalJSON() ([]byte, error) {
	type Alias Story
	return json.Marshal(&struct {
		*Alias
		Keywords    []string  `json:"keywords"`
		PublishDate *string   `json:"publish_date,omitempty"`
		CreatedAt   string    `json:"created_at"`
		UpdatedAt   string    `json:"updated_at"`
	}{
		Alias:       (*Alias)(s),
		Keywords:    s.KeywordsList(),
		PublishDate: formatNullTime(s.PublishDate),
		CreatedAt:   s.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   s.UpdatedAt.Format(time.RFC3339),
	})
}

// CreateVersion creates a snapshot of the current story state
func (s *Story) CreateVersion(db *gorm.DB) (*StoryVersion, error) {
	version := &StoryVersion{
		StoryID:       s.ID,
		VersionNumber: s.VersionNumber,
		Title:         s.Title,
		Author:        s.Author,
		Content:       s.Content,
		Summary:       s.Summary,
		Keywords:      s.Keywords,
		CreatedAt:     time.Now(),
	}
	return version, nil
}

// StoryVersion represents a historical version of a story
type StoryVersion struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	StoryID       uint      `gorm:"not null;index" json:"story_id"`
	VersionNumber int       `gorm:"not null" json:"version_number"`
	Title         string    `gorm:"size:500" json:"title"`
	Author        string    `gorm:"size:200" json:"author"`
	Content       string    `gorm:"type:text" json:"content"`
	Summary       string    `gorm:"type:text" json:"summary"`
	Keywords      string    `gorm:"size:500" json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

// KeywordsList returns keywords as a slice
func (sv *StoryVersion) KeywordsList() []string {
	if sv.Keywords == "" {
		return []string{}
	}
	return strings.Split(sv.Keywords, ",")
}

// MarshalJSON customizes JSON serialization
func (sv *StoryVersion) MarshalJSON() ([]byte, error) {
	type Alias StoryVersion
	return json.Marshal(&struct {
		*Alias
		Keywords  []string `json:"keywords"`
		CreatedAt string   `json:"created_at"`
	}{
		Alias:     (*Alias)(sv),
		Keywords:  sv.KeywordsList(),
		CreatedAt: sv.CreatedAt.Format(time.RFC3339),
	})
}

// ListmonkConfig represents Listmonk configuration settings
type ListmonkConfig struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	ListmonkURL      string    `gorm:"size:500;not null" json:"listmonk_url"`
	APIUsername      string    `gorm:"size:200;not null" json:"api_username"`
	APIToken         string    `gorm:"size:500;not null" json:"-"` // Never expose in JSON
	DefaultListID    *int      `json:"default_list_id,omitempty"`
	DefaultTemplateID *int     `json:"default_template_id,omitempty"`
	DefaultFromEmail string    `gorm:"size:200" json:"default_from_email,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Newsletter represents a newsletter campaign sent via Listmonk
type Newsletter struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	Name                string     `gorm:"size:500;not null" json:"name"`
	Subject             string     `gorm:"size:500;not null" json:"subject"`
	ListmonkCampaignID  *int       `json:"listmonk_campaign_id,omitempty"`
	ListmonkListID      *int       `json:"listmonk_list_id,omitempty"`
	TemplateID          *int       `json:"template_id,omitempty"`
	Status              string     `gorm:"size:50;default:'draft'" json:"status"`
	FromEmail           string     `gorm:"size:200" json:"from_email,omitempty"`
	ContentType         string     `gorm:"size:50;default:'richtext'" json:"content_type"`
	CreatedAt           time.Time  `json:"created_at"`
	SentAt              sql.NullTime `json:"sent_at,omitempty"`
	Stories             []*Story   `gorm:"many2many:newsletter_stories;" json:"-"`
}

// MarshalJSON customizes JSON serialization
func (n *Newsletter) MarshalJSON() ([]byte, error) {
	type Alias Newsletter
	storyIDs := make([]uint, len(n.Stories))
	for i, story := range n.Stories {
		storyIDs[i] = story.ID
	}
	return json.Marshal(&struct {
		*Alias
		SentAt     *string `json:"sent_at,omitempty"`
		CreatedAt  string  `json:"created_at"`
		StoryIDs   []uint  `json:"story_ids"`
		StoryCount int     `json:"story_count"`
	}{
		Alias:      (*Alias)(n),
		SentAt:     formatNullTime(n.SentAt),
		CreatedAt:  n.CreatedAt.Format(time.RFC3339),
		StoryIDs:   storyIDs,
		StoryCount: len(n.Stories),
	})
}

// Helper function to format sql.NullTime
func formatNullTime(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	formatted := nt.Time.Format(time.RFC3339)
	return &formatted
}
