# Story Manager - Architecture Documentation

## Table of Contents
1. [System Overview](#system-overview)
2. [Architecture Diagram](#architecture-diagram)
3. [Components](#components)
4. [Data Flow](#data-flow)
5. [Database Schema](#database-schema)
6. [Design Patterns](#design-patterns)
7. [Technology Stack](#technology-stack)
8. [Security Considerations](#security-considerations)

---

## System Overview

Story Manager is a web-based application for collecting, managing, and compiling web articles into newsletters. The system uses a traditional three-tier architecture:

- **Presentation Layer** - HTML/CSS/JavaScript frontend
- **Application Layer** - Flask-based REST API
- **Data Layer** - SQLite database with SQLAlchemy ORM

### Key Characteristics

- **Monolithic Architecture** - Single application serving both frontend and API
- **Server-Side Rendering** - Jinja2 templates for HTML generation
- **RESTful API** - JSON-based API for client-server communication
- **Persistent Storage** - SQLite for data persistence
- **Stateless** - No session management (currently)

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                         Browser                              │
│  ┌────────────┐  ┌──────────────┐  ┌─────────────────────┐ │
│  │   HTML     │  │     CSS      │  │    JavaScript       │ │
│  │ Templates  │  │  (style.css) │  │   (script.js)       │ │
│  └────────────┘  └──────────────┘  └─────────────────────┘ │
└──────────────────────┬──────────────────────────────────────┘
                       │ HTTP/HTTPS
                       │ (JSON for API, HTML for pages)
                       ↓
┌─────────────────────────────────────────────────────────────┐
│                    Flask Application (app.py)                │
│  ┌─────────────────────────────────────────────────────────┐│
│  │                    Route Handlers                        ││
│  │  • Page Routes (/, /stories, /newsletter)               ││
│  │  • API Routes (/api/submit, /api/story/*, etc.)        ││
│  └─────────────────────────────────────────────────────────┘│
│  ┌─────────────────────────────────────────────────────────┐│
│  │                  Business Logic                          ││
│  │  • Story Extraction (extractor.py)                      ││
│  │  • Version Management                                    ││
│  │  • Search & Filter                                       ││
│  └─────────────────────────────────────────────────────────┘│
│  ┌─────────────────────────────────────────────────────────┐│
│  │                   Data Access Layer                      ││
│  │  • SQLAlchemy ORM (models.py)                           ││
│  │  • Story Model                                           ││
│  │  • StoryVersion Model                                    ││
│  └─────────────────────────────────────────────────────────┘│
└──────────────────────┬──────────────────────────────────────┘
                       │ SQL Queries
                       ↓
┌─────────────────────────────────────────────────────────────┐
│                    SQLite Database                           │
│  ┌──────────────┐         ┌─────────────────────┐          │
│  │   stories    │────┐    │  story_versions      │          │
│  │   table      │    │    │     table            │          │
│  └──────────────┘    │    └─────────────────────┘          │
│                      └──── Foreign Key Relationship         │
└─────────────────────────────────────────────────────────────┘

External Services:
┌─────────────────┐
│  Web Articles   │ ──→ Fetched by StoryExtractor
│  (HTTP/HTTPS)   │     • newspaper3k library
└─────────────────┘     • BeautifulSoup4 fallback
```

---

## Components

### 1. Frontend Layer

**Location:** `templates/` and `static/`

**Responsibilities:**
- User interface rendering
- Form handling
- AJAX requests to API
- Client-side interactions (modals, editing)

**Key Files:**
- `base.html` - Base template with navigation (40 lines)
- `index.html` - Story submission form (50 lines)
- `stories.html` - Story management interface (261 lines)
- `newsletter.html` - Newsletter compilation view (85 lines)
- `style.css` - Application styles (465 lines)
- `script.js` - Form submission logic (32 lines)

**Technologies:**
- Jinja2 templating
- Vanilla JavaScript (no frameworks)
- CSS3 with Flexbox/Grid
- Fetch API for AJAX

### 2. Application Layer

**Location:** `app.py`, `extractor.py`

**Responsibilities:**
- HTTP request routing
- Business logic execution
- Response formatting
- Story extraction from URLs

**Key Files:**
- `app.py` - Main application (268 lines)
  - 10 route handlers
  - Database initialization
  - Error handling

- `extractor.py` - Content extraction (107 lines)
  - newspaper3k integration
  - BeautifulSoup fallback
  - Error handling

**Design:**
- RESTful API design
- Stateless request handling
- JSON request/response
- Exception handling with rollback

### 3. Data Layer

**Location:** `models.py`

**Responsibilities:**
- Database schema definition
- ORM mappings
- Data validation
- Serialization

**Key Files:**
- `models.py` - Database models (89 lines)
  - Story model (main entity)
  - StoryVersion model (history tracking)
  - Relationships and constraints

**Technologies:**
- SQLAlchemy ORM
- SQLite database
- Database migrations (manual)

---

## Data Flow

### Story Submission Flow

```
1. User enters URL + keywords in form
   ↓
2. JavaScript validates and submits via POST /api/submit
   ↓
3. Flask receives JSON request
   ↓
4. Check if URL already exists in database
   ├─ Yes → Return 409 Conflict
   └─ No → Continue
   ↓
5. StoryExtractor fetches URL
   ├─ newspaper3k attempts extraction
   └─ Falls back to BeautifulSoup if needed
   ↓
6. Create Story object with extracted data
   ↓
7. Save to database (version_number = 1)
   ↓
8. Return JSON response with story data
   ↓
9. JavaScript displays success message
```

### Story Edit Flow

```
1. User clicks "View Details" on story card
   ↓
2. Fetch story via GET /api/story/<id>
   AND
   Fetch versions via GET /api/story/<id>/versions
   ↓
3. Render modal with story details and version history
   ↓
4. User clicks "Edit" button
   ↓
5. Modal switches to edit mode (form fields shown)
   ↓
6. User modifies fields and clicks "Save"
   ↓
7. JavaScript submits via PUT /api/story/<id>/edit
   ↓
8. Flask creates StoryVersion snapshot (current state)
   ↓
9. Update Story fields with new values
   ↓
10. Increment version_number
    ↓
11. Commit transaction to database
    ↓
12. Return updated story data
    ↓
13. JavaScript reloads modal and page
```

### Version Revert Flow

```
1. User views version history in modal
   ↓
2. User clicks "Revert to this version" on version X
   ↓
3. JavaScript submits POST /api/story/<id>/revert/X
   ↓
4. Flask retrieves StoryVersion with version_number = X
   ↓
5. Create snapshot of current state
   ↓
6. Copy fields from version X to Story
   ↓
7. Increment version_number
   ↓
8. Commit transaction
   ↓
9. Return updated story
   ↓
10. JavaScript reloads modal and page
```

---

## Database Schema

### Entity Relationship Diagram

```
┌─────────────────────────────────────────┐
│              stories                     │
├─────────────────────────────────────────┤
│ id (PK)               INTEGER            │
│ url                   VARCHAR(500) UNIQUE│
│ title                 VARCHAR(500)       │
│ author                VARCHAR(200)       │
│ content               TEXT               │
│ summary               TEXT               │
│ publish_date          DATETIME           │
│ created_at            DATETIME           │
│ updated_at            DATETIME           │
│ keywords              VARCHAR(500)       │
│ version_number        INTEGER            │
└─────────────────────────────────────────┘
                 │
                 │ 1
                 │
                 │ has many
                 │
                 │ *
                 ↓
┌─────────────────────────────────────────┐
│          story_versions                  │
├─────────────────────────────────────────┤
│ id (PK)               INTEGER            │
│ story_id (FK)         INTEGER            │
│ version_number        INTEGER            │
│ title                 VARCHAR(500)       │
│ author                VARCHAR(200)       │
│ content               TEXT               │
│ summary               TEXT               │
│ keywords              VARCHAR(500)       │
│ created_at            DATETIME           │
└─────────────────────────────────────────┘

Constraints:
- stories.url: UNIQUE
- story_versions.story_id: FOREIGN KEY → stories.id
- CASCADE DELETE: Deleting story deletes all versions
```

### Field Descriptions

**stories table:**
- `id` - Auto-incrementing primary key
- `url` - Original article URL (unique constraint)
- `title` - Article headline
- `author` - Author name(s)
- `content` - Full article text
- `summary` - Condensed version or excerpt
- `publish_date` - Original publication timestamp
- `created_at` - When story was added to system
- `updated_at` - Last modification timestamp
- `keywords` - Comma-separated tags
- `version_number` - Current version (starts at 1)

**story_versions table:**
- `id` - Auto-incrementing primary key
- `story_id` - Reference to parent story
- `version_number` - Version identifier
- `title` - Title at this version
- `author` - Author at this version
- `content` - Content at this version
- `summary` - Summary at this version
- `keywords` - Keywords at this version
- `created_at` - When version was created

### Indexes

Current (implicit):
- PRIMARY KEY on `id` columns (automatic index)
- UNIQUE on `stories.url` (automatic index)

Recommended for production:
```sql
CREATE INDEX idx_stories_keywords ON stories(keywords);
CREATE INDEX idx_stories_created_at ON stories(created_at);
CREATE INDEX idx_story_versions_story_id ON story_versions(story_id);
```

---

## Design Patterns

### 1. Model-View-Controller (MVC)

**Model:** `models.py` (Story, StoryVersion)
**View:** `templates/*.html` (Jinja2 templates)
**Controller:** `app.py` (route handlers)

### 2. Repository Pattern

Implicit via SQLAlchemy ORM:
```python
Story.query.filter_by(id=1).first()
Story.query.order_by(Story.created_at.desc()).all()
```

### 3. Factory Pattern

StoryExtractor creates Story objects:
```python
extractor = StoryExtractor()
extracted_data = extractor.extract(url)
new_story = Story(**extracted_data)
```

### 4. Snapshot Pattern

Version control uses snapshots:
```python
version = story.create_version()  # Snapshot current state
db.session.add(version)
# Then modify story
```

### 5. Strategy Pattern

Story extraction uses multiple strategies:
- Primary: newspaper3k
- Fallback: BeautifulSoup

### 6. Data Transfer Object (DTO)

`to_dict()` methods convert models to JSON:
```python
story.to_dict()  # Returns serializable dictionary
```

---

## Technology Stack

### Backend

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|---------|
| Web Framework | Flask | 3.0.0 | HTTP routing, templating |
| ORM | SQLAlchemy | 2.0.44 | Database abstraction |
| Database | SQLite | 3.x | Data persistence |
| Story Extraction | newspaper3k | 0.2.8 | Article parsing |
| HTML Parsing | BeautifulSoup4 | 4.12.2 | Fallback extraction |
| HTTP Client | requests | 2.31.0 | URL fetching |

### Frontend

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Templating | Jinja2 | 3.1.2 | Server-side HTML rendering |
| Styling | CSS3 | - | Layout and design |
| Scripting | JavaScript (ES6) | - | Client-side interactions |
| HTTP Client | Fetch API | - | AJAX requests |

### Development

| Tool | Purpose |
|------|---------|
| Python venv | Virtual environment |
| pip | Package management |
| Git | Version control |
| SQLite CLI | Database inspection |

---

## Security Considerations

### Current Security Posture

**Implemented:**
- Input validation (URL required, type checking)
- SQL injection prevention (via SQLAlchemy parameterization)
- XSS prevention (Jinja2 auto-escaping)
- CSRF protection (implicit via same-origin)

**Not Implemented (suitable for local use only):**
- Authentication/Authorization
- Rate limiting
- HTTPS enforcement
- API keys
- Input sanitization for user content
- Content Security Policy headers

### Threats and Mitigations

| Threat | Current Mitigation | Recommended for Production |
|--------|-------------------|---------------------------|
| SQL Injection | SQLAlchemy parameterized queries | Same + input validation |
| XSS | Jinja2 auto-escaping | Same + CSP headers |
| CSRF | Same-origin policy | CSRF tokens |
| Unauthorized Access | None (local only) | Authentication + authorization |
| DoS | None | Rate limiting |
| Data Breach | None (local database) | Encryption at rest |
| Man-in-the-Middle | None (HTTP) | HTTPS only |

### Production Security Checklist

For deployment in multi-user environment:

- [ ] Implement user authentication (OAuth, JWT)
- [ ] Add authorization (role-based access)
- [ ] Enable HTTPS with valid certificate
- [ ] Add CSRF protection
- [ ] Implement rate limiting
- [ ] Sanitize user inputs
- [ ] Add Content Security Policy headers
- [ ] Enable SQL injection protection (already done via ORM)
- [ ] Add XSS protection (mostly done via Jinja2)
- [ ] Implement audit logging
- [ ] Set up database backups
- [ ] Use environment variables for secrets
- [ ] Disable debug mode
- [ ] Add input validation on all endpoints

---

## Scalability Considerations

### Current Limitations

- **Single-threaded** - Flask development server
- **File-based database** - SQLite (not for high concurrency)
- **No caching** - Every request hits database
- **Synchronous I/O** - Blocking story extraction

### Scaling Strategies

**Vertical Scaling (Single Server):**
1. Use production WSGI server (Gunicorn, uWSGI)
2. Add connection pooling
3. Implement query caching (Redis)
4. Optimize database indexes

**Horizontal Scaling (Multiple Servers):**
1. Move to PostgreSQL/MySQL
2. Use load balancer (Nginx, HAProxy)
3. Shared session store (Redis)
4. CDN for static assets

**Asynchronous Processing:**
1. Queue story extraction jobs (Celery + Redis)
2. Background workers for URL fetching
3. Async/await for I/O operations

---

## Future Architecture Improvements

### Microservices Option

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Frontend   │────→│   API        │────→│  Database    │
│   Service    │     │   Gateway    │     │  Service     │
└──────────────┘     └──────────────┘     └──────────────┘
                            │
                            ├──→ Story Extraction Service
                            ├──→ Version Control Service
                            └──→ Newsletter Service
```

### Event-Driven Architecture

```
Story Submitted → Event Bus → [Extraction Worker, Indexing Worker, Notification Worker]
```

### Caching Layers

```
Client → CDN → API Server → Redis Cache → Database
```

---

**Version:** 2.0
**Last Updated:** October 2025
