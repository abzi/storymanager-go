# Story Manager - AI Assistant Context

This document provides context for AI assistants (like Claude, GPT-4, etc.) working with this codebase. It explains the project structure, common tasks, and how to effectively assist developers.

---

## Quick Project Summary

**What it is:** A web application for saving web articles, editing them, tracking version history, and compiling newsletters.

**Tech stack:** Python/Flask backend, SQLite database, Jinja2 templates, vanilla JavaScript frontend.

**Current version:** 2.0 (with version control features)

**Lines of code:** ~1,200 total (excluding documentation)

---

## File Map and Purposes

### Core Application Files

| File | Lines | Purpose | Key Functions/Classes |
|------|-------|---------|---------------------|
| `app.py` | 268 | Main application, all routes | 10 route handlers, Flask app configuration |
| `models.py` | 89 | Database models | `Story`, `StoryVersion` classes |
| `extractor.py` | 107 | URL content extraction | `StoryExtractor.extract()` |

### Frontend Files

| File | Lines | Purpose |
|------|-------|---------|
| `templates/base.html` | 40 | Base template with navigation |
| `templates/index.html` | 50 | Story submission form |
| `templates/stories.html` | 261 | Story management (includes version control UI) |
| `templates/newsletter.html` | 85 | Newsletter compilation view |
| `static/style.css` | 465 | All application styles |
| `static/script.js` | 32 | Form submission logic |

### Configuration Files

| File | Purpose |
|------|---------|
| `requirements.txt` | Python dependencies |
| `.gitignore` | Git ignore rules |
| `run.sh` | Quick start script |
| `CLAUDE.md` | Project specifications |

### Documentation (this folder)

| File | Purpose |
|------|---------|
| `USER_GUIDE.md` | End-user documentation |
| `API.md` | API reference for developers |
| `DEVELOPMENT.md` | Developer setup and workflow |
| `ARCHITECTURE.md` | System design and structure |
| `AI_CONTEXT.md` | This file (for AI assistants) |
| `CHANGELOG.md` | Version history |

---

## Common Tasks for AI Assistants

### 1. Adding a New Feature

**Steps:**
1. Identify which files need changes (usually `app.py`, `models.py`, templates)
2. If adding model fields: update `models.py`, `to_dict()` method, and database
3. If adding API endpoint: add route in `app.py`, update `doc/API.md`
4. If adding UI: update templates and possibly `style.css`
5. Test the changes
6. Update relevant documentation

**Example:** "Add a 'favorite' flag to stories"
- Add `is_favorite = db.Column(db.Boolean, default=False)` to Story model
- Add favorite field to `to_dict()` method
- Add star icon to story cards in `stories.html`
- Add filter route `/api/stories?favorite=true`
- Update API.md documentation

### 2. Fixing a Bug

**Steps:**
1. Identify the affected component (frontend JS, backend route, database)
2. Check error messages and stack traces
3. Locate the problematic code
4. Fix and test
5. Consider if documentation needs updates

**Example:** "Story extraction fails for certain URLs"
- Check `extractor.py`  - StoryExtractor class
- Look at error handling in try/except blocks
- Test with problematic URL
- Add better fallback logic
- Update error messages

### 3. Modifying Database Schema

**Current approach (development):**
1. Update models in `models.py`
2. Delete `instance/stories.db`
3. Restart application (creates new schema)

**Important:** In production, use migrations (Alembic)

**Example:** "Add a 'source' field to track publication source"
```python
# In models.py Story class:
source = db.Column(db.String(200), nullable=True)

# In to_dict():
'source': self.source
```

### 4. Styling Changes

**All styles in:** `static/style.css`

**Structure:**
- Reset and base styles (lines 1-60)
- Navigation (lines 21-54)
- Cards and forms (lines 62-99)
- Buttons (lines 101-154)
- Messages and loading (lines 156-194)
- Story grid (lines 196-235)
- Modal (lines 237-325)
- Version control styles (lines 327-465)
- Newsletter styles (lines 467-565)
- Responsive (lines 567-622)

**When to add new styles:**
- New UI component → Add new section with comment
- Modify existing → Find relevant section
- Responsive → Check media queries at bottom

### 5. API Endpoint Changes

**All routes in:** `app.py`

**Current endpoints:**
- Page routes: `/`, `/stories`, `/newsletter`
- API routes: `/api/submit`, `/api/stories`, `/api/story/<id>`, `/api/story/<id>/edit`, `/api/story/<id>/versions`, `/api/story/<id>/revert/<version>`, `/api/delete/<id>`

**Adding new endpoint template:**
```python
@app.route('/api/your-endpoint', methods=['POST'])
def your_endpoint():
    try:
        data = request.get_json()
        # Your logic here
        db.session.commit()
        return jsonify({'success': True, 'data': result})
    except Exception as e:
        db.session.rollback()
        return jsonify({'success': False, 'error': str(e)}), 500
```

---

## Key Concepts to Understand

### Version Control System

**How it works:**
1. Stories start at version 1
2. Before each edit, current state saved to `story_versions` table
3. Version number increments
4. Reverting creates new version with old content (non-destructive)

**Database flow:**
```
Story v1 (current)
  ↓ edit
Story v2 (current) + StoryVersion v1 (history)
  ↓ edit
Story v3 (current) + StoryVersion v1,v2 (history)
  ↓ revert to v1
Story v4 (current, content from v1) + StoryVersion v1,v2,v3 (history)
```

**Code locations:**
- Model: `models.py` - Story.create_version()
- API: `app.py` - edit_story(), get_story_versions(), revert_story()
- UI: `templates/stories.html` - renderStoryView(), toggleEditMode(), revertToVersion()

### Story Extraction

**Two-stage process:**
1. **Primary:** newspaper3k library (good for news sites)
2. **Fallback:** BeautifulSoup (when newspaper3k fails)

**Code:** `extractor.py` - StoryExtractor class

**What gets extracted:**
- Title (required)
- Author (optional)
- Content (main text)
- Summary (condensed version)
- Publish date (when available)

**Limitations:**
- JavaScript-rendered content not supported
- Paywalled content fails
- Some sites block automated access

### Database Models

**Story (main entity):**
- Primary key: `id`
- Unique constraint: `url`
- Versions tracked: `version_number`
- Timestamps: `created_at`, `updated_at`

**StoryVersion (history):**
- Foreign key: `story_id` → `stories.id`
- CASCADE DELETE: Deleting story deletes all versions
- Stores snapshot of all editable fields

**Relationship:**
```python
# In Story model:
versions = db.relationship('StoryVersion', backref='story', cascade='all, delete-orphan')

# Access versions:
story = Story.query.get(1)
for version in story.versions:
    print(version.title)
```

---

## Code Patterns and Conventions

### Error Handling Pattern

```python
try:
    # Database operations
    db.session.commit()
    return jsonify({'success': True, 'data': result}), 200
except Exception as e:
    db.session.rollback()
    return jsonify({'success': False, 'error': str(e)}), 500
```

### Response Format Pattern

**Success:**
```json
{
  "success": true,
  "message": "Optional message",
  "data_key": { "actual": "data" }
}
```

**Error:**
```json
{
  "success": false,
  "error": "Error description"
}
```

### Frontend AJAX Pattern

```javascript
fetch('/api/endpoint', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data)
})
.then(response => response.json())
.then(data => {
    if (data.success) {
        // Handle success
    } else {
        alert('Error: ' + data.error);
    }
});
```

### Database Query Patterns

```python
# Get single
story = Story.query.get(id)  # or .get_or_404(id)

# Get all
stories = Story.query.all()

# Filter
stories = Story.query.filter_by(author='John').all()

# Search
stories = Story.query.filter(Story.title.contains(search_term)).all()

# Order
stories = Story.query.order_by(Story.created_at.desc()).all()
```

---

## Testing Strategies

### Manual API Testing

```bash
# Submit story
curl -X POST http://localhost:5000/api/submit \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com", "keywords": "test"}'

# Edit story
curl -X PUT http://localhost:5000/api/story/1/edit \
  -H "Content-Type: application/json" \
  -d '{"title": "New Title"}'

# Get versions
curl http://localhost:5000/api/story/1/versions

# Revert
curl -X POST http://localhost:5000/api/story/1/revert/1
```

### Frontend Testing

1. Start server: `python app.py`
2. Open browser: `http://localhost:5000`
3. Test workflows:
   - Submit story
   - View story details
   - Edit story
   - Check version history
   - Revert to previous version
   - Create newsletter

### Database Testing

```bash
sqlite3 instance/stories.db
SELECT * FROM stories;
SELECT * FROM story_versions;
```

---

## Common Gotchas

### 1. Database Schema Changes

**Problem:** Added new field but getting "no such column" error

**Solution:**
- Development: Delete `instance/stories.db` and restart
- Production: Create Alembic migration

### 2. Version History Not Showing

**Problem:** New story has no version history

**Reason:** Version history created on first **edit**, not on creation

**Expected:** Version history appears after editing at least once

### 3. JSON Parsing Errors

**Problem:** Frontend sending malformed JSON

**Check:**
- Proper quotes (double quotes in JSON)
- Escaped characters
- Valid JSON structure

### 4. Story Extraction Fails

**Reasons:**
- JavaScript-heavy sites (not supported)
- Paywalls
- Site blocks automated access
- Invalid URL

**Solution:** Use fallback BeautifulSoup or manual entry

### 5. Modal Not Closing

**Problem:** JavaScript errors prevent modal close

**Check:**
- Browser console (F12)
- JavaScript syntax errors
- Missing event listeners

---

## When Helping Developers

### Questions to Ask

1. **What are you trying to achieve?**
   - New feature, bug fix, modification?

2. **Which part is affected?**
   - Frontend, backend, database, all?

3. **Have you tested it?**
   - What's the error message?
   - Which browser/Python version?

4. **Any constraints?**
   - Must maintain backward compatibility?
   - Production system (can't delete database)?

### Provide Complete Solutions

**Good response includes:**
1. Explanation of the issue
2. Code changes (with file names and line numbers)
3. Testing steps
4. Documentation updates needed
5. Potential edge cases or considerations

**Example:**
```
To add a favorite feature:

1. Update models.py (line 20, after keywords field):
   is_favorite = db.Column(db.Boolean, default=False)

2. Update models.py to_dict() (line 41, before return):
   'is_favorite': self.is_favorite

3. Update app.py /api/story/<id>/edit endpoint (line 150):
   if 'is_favorite' in data:
       story.is_favorite = data['is_favorite']

4. Update templates/stories.html (line 22, after title):
   {% if story.is_favorite %}⭐{% endif %}

5. Test:
   - Delete database
   - Restart server
   - Submit story
   - Edit to mark as favorite
   - Verify star appears

6. Update doc/API.md to document new field
```

---

## Project History

### Version 1.0 (Initial)
- Basic story submission
- Story viewing
- Search functionality
- Newsletter compilation

### Version 2.0 (Current)
- **Story editing**
- **Version control system**
- Version history tracking
- Revert to previous versions
- Enhanced modal UI

---

## Future Enhancements (Ideas)

These are not implemented but commonly requested:

1. **User Authentication**
   - Multi-user support
   - Login/logout
   - User-specific stories

2. **Tags System**
   - Replace comma-separated keywords with proper tag model
   - Tag autocomplete
   - Tag-based filtering

3. **Full-Text Search**
   - Search in content, not just keywords
   - Elasticsearch integration

4. **Export Features**
   - PDF export
   - EPUB generation
   - Email newsletters

5. **Batch Operations**
   - Delete multiple stories
   - Bulk edit keywords
   - Mass export

6. **Story Sources**
   - RSS feed integration
   - Scheduled fetching
   - Twitter/social media links

7. **Analytics**
   - Reading statistics
   - Popular keywords
   - Source tracking

---

## Quick Reference

### Start Development
```bash
source venv/bin/activate
python app.py
```

### Database Location
```
instance/stories.db
```

### View Logs
Check terminal where `python app.py` is running

### Test API
```bash
curl http://localhost:5000/api/stories
```

### Restart After Changes
- Python code: Auto-reload (debug mode)
- Templates: Auto-reload
- Static files: May need hard refresh (Ctrl+Shift+R)

---

## Getting Oriented Quickly

**New to this codebase? Start here:**

1. Read `CLAUDE.md` - Project goals
2. Skim `README.md` - Quick overview
3. Look at `app.py` - See all routes
4. Check `models.py` - Understand data structure
5. Browse `templates/stories.html` - See main UI
6. Read this file - Understand AI assistance context

**Need to make a change?**

1. Identify component (API, model, UI)
2. Find relevant file (use file map above)
3. Make change
4. Test locally
5. Update documentation if needed

---

## AI Assistant Best Practices

### Do:
✅ Provide file names and line numbers
✅ Explain why, not just what
✅ Consider edge cases
✅ Suggest testing steps
✅ Update documentation
✅ Follow existing patterns
✅ Check dependencies

### Don't:
❌ Make assumptions about requirements
❌ Ignore error handling
❌ Forget database changes
❌ Skip testing suggestions
❌ Use unfamiliar libraries without asking
❌ Break existing functionality
❌ Ignore documentation updates

---

**Document Version:** 2.0
**Last Updated:** October 2025
**For AI Assistants:** Claude, GPT-4, and other code-capable AI systems
