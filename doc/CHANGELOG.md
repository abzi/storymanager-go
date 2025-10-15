# Changelog

All notable changes to Story Manager will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [2.0.0] - 2025-10-15

### Added
- **Story Editing** - Full inline editing of all story fields
  - Edit title, author, content, summary, and keywords
  - Save/Cancel buttons in modal
  - Real-time UI updates after edits
- **Version Control System** - Complete version history tracking
  - Automatic version snapshots before each edit
  - Version number auto-increments
  - View all previous versions with metadata
  - Revert to any previous version (non-destructive)
- **Enhanced Story Modal** - Improved view details interface
  - Edit button in modal header
  - Toggle between view and edit modes
  - Version history section at bottom
  - Visual indicators for current version
- **API Endpoints** for version control
  - `PUT /api/story/<id>/edit` - Edit story and create version
  - `GET /api/story/<id>/versions` - Get version history
  - `POST /api/story/<id>/revert/<version>` - Revert to version
- **Database Schema Updates**
  - Added `updated_at` field to Story model
  - Added `version_number` field to Story model
  - Created `StoryVersion` model for history tracking
  - Foreign key relationship between models
- **CSS Enhancements** for version control UI
  - Modal header with action buttons
  - Edit form styling
  - Version history cards
  - Current version badge
- **Documentation** - Comprehensive documentation suite
  - User Guide (`doc/USER_GUIDE.md`)
  - API Documentation (`doc/API.md`)
  - Development Guide (`doc/DEVELOPMENT.md`)
  - Architecture Documentation (`doc/ARCHITECTURE.md`)
  - AI Assistant Context (`doc/AI_CONTEXT.md`)
  - Changelog (this file)

### Changed
- Modal UI redesigned with header and action buttons
- Story metadata now includes version information
- Updated all API responses to include version fields
- Enhanced stories.html with version control JavaScript

### Technical Details
- **Lines of Code:** ~1,200 total (excluding docs)
- **New Database Tables:** 1 (story_versions)
- **New API Endpoints:** 3
- **New Documentation Pages:** 6

---

## [1.0.0] - 2025-10-15

### Added
- **Story Submission** - Extract and save stories from URLs
  - URL input with keyword tagging
  - Automatic content extraction using newspaper3k
  - BeautifulSoup fallback for problematic sites
  - Duplicate URL prevention
- **Story Management** - Browse and manage saved stories
  - Grid view of all stories
  - Story cards with title, author, summary, keywords
  - View full story in modal
  - Delete stories
  - Select stories for newsletter
- **Search Functionality** - Find stories by keywords or title
  - Real-time search
  - Filter by keywords
  - Search in titles
- **Newsletter Compilation** - Create newsletters from selected stories
  - Professional layout
  - Story numbering
  - Author attribution
  - Keywords display
  - Print to PDF capability
  - Copy HTML to clipboard
- **Web Interface** - Complete user interface
  - Base template with navigation
  - Story submission form
  - Stories browsing page
  - Newsletter view
  - Responsive design
  - Modern CSS styling
- **Database** - SQLite with SQLAlchemy ORM
  - Story model with all fields
  - Automatic timestamp tracking
  - URL uniqueness constraint
- **API Endpoints**
  - `POST /api/submit` - Submit new story
  - `GET /api/stories` - Get all stories (with search)
  - `GET /api/story/<id>` - Get single story
  - `DELETE /api/delete/<id>` - Delete story
- **Story Extraction** - Multi-method extraction system
  - Primary: newspaper3k library
  - Fallback: BeautifulSoup
  - Error handling and reporting
- **Configuration**
  - Quick start script (`run.sh`)
  - Requirements file
  - Git ignore rules
  - Project specifications (`CLAUDE.md`)

### Technical Details
- **Framework:** Flask 3.0.0
- **Database:** SQLite with SQLAlchemy
- **Story Extraction:** newspaper3k, BeautifulSoup4
- **Frontend:** Vanilla JavaScript, CSS3, Jinja2
- **Python Version:** 3.8+

---

## Version History Summary

| Version | Date | Description |
|---------|------|-------------|
| 2.0.0 | 2025-10-15 | Added story editing and version control |
| 1.0.0 | 2025-10-15 | Initial release with core features |

---

## Upgrade Notes

### Upgrading from 1.0.0 to 2.0.0

**Database Schema Changes:**

The database schema has been updated with new fields and tables. Follow these steps:

**Development Environment:**
1. Backup your database (if you have important data):
   ```bash
   cp instance/stories.db instance/stories.db.backup
   ```

2. Delete the old database:
   ```bash
   rm instance/stories.db
   ```

3. Restart the application (creates new schema):
   ```bash
   python app.py
   ```

**Production Environment (when Alembic is implemented):**
```bash
alembic upgrade head
```

**Breaking Changes:**
- None - All existing API endpoints remain backward compatible
- New fields (`updated_at`, `version_number`) have default values

**New Dependencies:**
- None - All dependencies remain the same

---

## Future Roadmap

### Planned for 3.0.0
- [ ] User authentication and authorization
- [ ] Multi-user support
- [ ] Tag system (replace comma-separated keywords)
- [ ] Full-text search in content
- [ ] RSS feed integration
- [ ] Batch operations
- [ ] Analytics dashboard

### Planned for 2.1.0
- [ ] Export to PDF
- [ ] Export to EPUB
- [ ] Email newsletter sending
- [ ] Story categories
- [ ] Story ratings
- [ ] Comments system

### Under Consideration
- [ ] Mobile app
- [ ] Browser extension
- [ ] API authentication
- [ ] Rate limiting
- [ ] Caching layer
- [ ] Async story extraction
- [ ] PostgreSQL support
- [ ] Docker deployment

---

## Contributing

See `doc/DEVELOPMENT.md` for development guidelines and contribution process.

---

## Links

- **Repository:** https://github.com/abzi/storymanager
- **Documentation:** `doc/` folder
- **Issues:** https://github.com/abzi/storymanager/issues
- **Discussions:** https://github.com/abzi/storymanager/discussions

---

**Maintained by:** Story Manager Development Team
**License:** MIT
