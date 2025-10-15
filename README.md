# Story Sammler - Go Edition

A complete rewrite of the Story Manager application in Go, providing a single-binary deployment with embedded templates and static files.

## Features

- Single binary application - no dependencies required
- Embedded templates and static files
- SQLite database with GORM
- Story extraction from URLs using go-readability and goquery
- Version control system for story editing
- Listmonk integration for newsletter campaigns
- RESTful API
- Web interface

## Architecture

### Tech Stack

- **Language**: Go 1.25+
- **Web Framework**: Gorilla Mux
- **Database**: SQLite with GORM
- **Story Extraction**: go-readability, goquery
- **HTTP Client**: Standard library

### Project Structure

```
storysammler-go/
├── main.go                  # Application entry point
├── pkg/
│   ├── database/           # Database initialization
│   │   └── database.go
│   ├── models/             # Data models
│   │   └── models.go
│   ├── services/           # Business logic
│   │   ├── extractor.go   # Story extraction service
│   │   └── listmonk.go    # Listmonk API integration
│   └── handlers/           # HTTP handlers
│       ├── handlers.go    # API handlers
│       └── templates.go   # Template rendering
├── templates/              # HTML templates (embedded)
├── static/                 # CSS/JS files (embedded)
├── build.sh               # Build script
└── go.mod                 # Go modules
```

## Installation

### Prerequisites

- Go 1.25 or higher

### Building from Source

```bash
# Clone the repository
git clone <repository-url>
cd storysammler-go

# Download dependencies
go mod tidy

# Build the application
go build -o storysammler .

# Or use the build script
./build.sh
```

### Cross-Platform Build

```bash
# Build for all platforms
./build.sh all
```

This will create binaries for:
- Linux (AMD64, ARM64)
- MacOS (AMD64, ARM64/Apple Silicon)
- Windows (AMD64)

## Usage

### Running the Application

```bash
# Run with default settings
./storysammler

# The application will start on http://0.0.0.0:5000
```

### Configuration

Configuration is done via environment variables:

```bash
# Database path
export DB_PATH="./stories.db"

# Server host
export HOST="0.0.0.0"

# Server port
export PORT="5000"

# Run the application
./storysammler
```

### Docker Deployment (Optional)

```bash
# Create Dockerfile
cat > Dockerfile <<EOF
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -ldflags="-s -w" -o storysammler .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/storysammler .
EXPOSE 5000
CMD ["./storysammler"]
EOF

# Build and run
docker build -t storysammler .
docker run -p 5000:5000 -v $(pwd)/data:/root storysammler
```

## API Endpoints

### Stories

- `POST /api/submit` - Submit a new story
- `GET /api/stories` - Get all stories (with optional search)
- `GET /api/story/{id}` - Get a single story
- `PUT /api/story/{id}/edit` - Edit a story
- `GET /api/story/{id}/versions` - Get version history
- `POST /api/story/{id}/revert/{version}` - Revert to a previous version
- `DELETE /api/delete/{id}` - Delete a story

### Listmonk Configuration

- `GET /api/listmonk/config` - Get Listmonk configuration
- `POST /api/listmonk/config` - Save Listmonk configuration
- `POST /api/listmonk/test` - Test Listmonk connection
- `GET /api/listmonk/lists` - Get mailing lists
- `GET /api/listmonk/templates` - Get templates

### Newsletters

- `POST /api/newsletter/create` - Create a newsletter campaign
- `POST /api/newsletter/{id}/send` - Send a newsletter
- `GET /api/newsletters` - Get all newsletters
- `GET /api/newsletter/{id}` - Get a specific newsletter
- `PUT /api/newsletter/{id}/status` - Update newsletter status

### Web Pages

- `GET /` - Home page (story submission)
- `GET /stories` - View all stories
- `GET /newsletter` - Newsletter compilation
- `GET /settings` - Listmonk configuration

## Development

### Running in Development Mode

When running from the source directory with templates and static folders present, the application will use filesystem files instead of embedded ones for easier development:

```bash
go run main.go
```

### Adding Dependencies

```bash
go get <package-name>
go mod tidy
```

### Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Database Schema

### Tables

**stories**
- id (PRIMARY KEY)
- url (UNIQUE)
- title
- author
- content
- summary
- publish_date
- created_at
- updated_at
- keywords
- version_number

**story_versions**
- id (PRIMARY KEY)
- story_id (FOREIGN KEY → stories.id)
- version_number
- title, author, content, summary, keywords
- created_at

**listmonk_configs**
- id (PRIMARY KEY)
- listmonk_url
- api_username
- api_token
- default_list_id
- default_template_id
- default_from_email
- created_at, updated_at

**newsletters**
- id (PRIMARY KEY)
- name, subject
- listmonk_campaign_id
- listmonk_list_id
- template_id
- status
- from_email
- content_type
- created_at, sent_at

**newsletter_stories** (many-to-many)
- newsletter_id (FOREIGN KEY)
- story_id (FOREIGN KEY)

## Migration from Python Version

The Go version maintains API compatibility with the Python/Flask version. To migrate:

1. Build the Go binary
2. Copy your existing `stories.db` to the same directory
3. Stop the Python application
4. Start the Go application
5. The database schema will be automatically migrated if needed

## Advantages over Python Version

1. **Single Binary**: No need to install Python, pip, or dependencies
2. **Better Performance**: Go's compiled nature and concurrency
3. **Lower Memory Usage**: Typical memory footprint is 10-20MB
4. **Easy Deployment**: Just copy the binary
5. **Cross-Platform**: Build once, run anywhere
6. **Embedded Assets**: Templates and static files are embedded in the binary
7. **Fast Startup**: Application starts in milliseconds

## Performance

- Binary size: ~15-20MB (stripped)
- Memory usage: ~10-20MB at idle
- Startup time: < 100ms
- Concurrent requests: Handles thousands with Go's goroutines

## Troubleshooting

### Binary won't start

Check if the port is already in use:
```bash
lsof -i :5000
```

### Database locked

Ensure only one instance is running, or change the DB_PATH

### Cannot extract stories

Check network connectivity and ensure the target website allows automated access

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests
5. Submit a pull request

## License

Same as the original Python version

## Changelog

### Version 1.0 (Go Rewrite)
- Complete rewrite in Go
- Single binary deployment
- Embedded templates and static files
- All features from Python v3.0
- Improved performance and resource usage
- Cross-platform support

## Future Enhancements

- [ ] WebSocket support for real-time updates
- [ ] Built-in metrics and monitoring
- [ ] GraphQL API option
- [ ] Full-text search with SQLite FTS5
- [ ] Export to multiple formats (PDF, EPUB, Markdown)
- [ ] RSS feed generation
- [ ] Multi-user support with authentication
- [ ] Scheduled story fetching
- [ ] Content caching layer

## Contact

For questions or issues, please open an issue on the GitHub repository.
