package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"storysammler/pkg/database"
	"storysammler/pkg/handlers"

	"github.com/gorilla/mux"
)

//go:embed all:templates
var templatesFS embed.FS

//go:embed all:static
var staticFS embed.FS

func main() {
	// Get configuration from environment or use defaults
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "stories.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	// Initialize database
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	log.Println("Database initialized successfully")

	// Create router
	router := mux.NewRouter()

	// Initialize handlers
	handler := handlers.NewHandler()

	// Create template handler with embedded templates
	templatesSubFS, err := fs.Sub(templatesFS, "templates")
	if err != nil {
		log.Fatalf("Failed to get templates subdirectory: %v", err)
	}

	// For development, use filesystem templates; for production, use embedded
	var templateHandler *handlers.TemplateHandler
	if _, err := os.Stat("templates"); err == nil {
		// Development mode: use filesystem
		templateHandler, err = handlers.NewTemplateHandler("templates")
		if err != nil {
			log.Printf("Warning: Failed to load templates from filesystem, trying embedded: %v", err)
			templateHandler, err = handlers.NewTemplateHandlerFromFS(templatesSubFS)
			if err != nil {
				log.Fatalf("Failed to load embedded templates: %v", err)
			}
		}
	} else {
		// Production mode: use embedded
		templateHandler, err = handlers.NewTemplateHandlerFromFS(templatesSubFS)
		if err != nil {
			log.Fatalf("Failed to load embedded templates: %v", err)
		}
	}

	// Page routes
	router.HandleFunc("/", templateHandler.IndexView).Methods("GET")
	router.HandleFunc("/stories", templateHandler.StoriesView).Methods("GET")
	router.HandleFunc("/newsletter", templateHandler.NewsletterView).Methods("GET")
	router.HandleFunc("/settings", templateHandler.SettingsView).Methods("GET")

	// API routes - Stories
	router.HandleFunc("/api/submit", handler.SubmitStory).Methods("POST")
	router.HandleFunc("/api/stories", handler.GetStories).Methods("GET")
	router.HandleFunc("/api/story/{id}", handler.GetStory).Methods("GET")
	router.HandleFunc("/api/story/{id}/edit", handler.EditStory).Methods("PUT")
	router.HandleFunc("/api/story/{id}/versions", handler.GetStoryVersions).Methods("GET")
	router.HandleFunc("/api/story/{id}/revert/{version}", handler.RevertStory).Methods("POST")
	router.HandleFunc("/api/delete/{id}", handler.DeleteStory).Methods("DELETE")

	// API routes - Listmonk Configuration
	router.HandleFunc("/api/listmonk/config", handler.GetListmonkConfig).Methods("GET")
	router.HandleFunc("/api/listmonk/config", handler.SaveListmonkConfig).Methods("POST")
	router.HandleFunc("/api/listmonk/test", handler.TestListmonkConnection).Methods("POST")
	router.HandleFunc("/api/listmonk/lists", handler.GetListmonkLists).Methods("GET")
	router.HandleFunc("/api/listmonk/templates", handler.GetListmonkTemplates).Methods("GET")

	// API routes - Newsletters
	router.HandleFunc("/api/newsletter/create", handler.CreateNewsletter).Methods("POST")
	router.HandleFunc("/api/newsletter/{id}/send", handler.SendNewsletter).Methods("POST")
	router.HandleFunc("/api/newsletters", handler.GetNewsletters).Methods("GET")
	router.HandleFunc("/api/newsletter/{id}", handler.GetNewsletter).Methods("GET")
	router.HandleFunc("/api/newsletter/{id}/status", handler.UpdateNewsletterStatus).Methods("PUT")

	// Static files - try filesystem first, then embedded
	staticSubFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("Failed to get static subdirectory: %v", err)
	}

	if _, err := os.Stat("static"); err == nil {
		// Development mode: use filesystem
		router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	} else {
		// Production mode: use embedded
		router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.FS(staticSubFS))))
	}

	// Start server
	addr := fmt.Sprintf("%s:%s", host, port)
	log.Printf("Starting server on http://%s", addr)
	log.Printf("Database: %s", dbPath)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
