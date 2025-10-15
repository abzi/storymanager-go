# Story Manager - Development Guide

## Table of Contents
1. [Development Setup](#development-setup)
2. [Project Structure](#project-structure)
3. [Development Workflow](#development-workflow)
4. [Testing](#testing)
5. [Database Management](#database-management)
6. [Adding New Features](#adding-new-features)
7. [Debugging](#debugging)
8. [Deployment](#deployment)

---

## Development Setup

### Prerequisites

- Python 3.8 or higher
- pip (Python package manager)
- git
- Virtual environment tool (venv)

### Initial Setup

1. **Clone the repository:**
```bash
git clone https://github.com/abzi/storymanager.git
cd storymanager
```

2. **Create and activate virtual environment:**
```bash
python3 -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
```

3. **Install dependencies:**
```bash
pip install -r requirements.txt
```

4. **Run the application:**
```bash
python app.py
```

The application will be available at `http://localhost:5000`

### Quick Start Script

For rapid development cycles:
```bash
./run.sh
```

This script:
- Creates venv if missing
- Activates virtual environment
- Installs dependencies
- Starts the Flask development server

---

## Project Structure

```
storysammler/
│
├── app.py                  # Main Flask application and routes
├── models.py               # SQLAlchemy database models
├── extractor.py            # Story extraction logic
├── requirements.txt        # Python dependencies
├── run.sh                  # Quick start script
├── CLAUDE.md               # Project specifications
│
├── instance/               # Flask instance folder (created at runtime)
│   └── stories.db          # SQLite database
│
├── templates/              # Jinja2 HTML templates
│   ├── base.html           # Base template with navigation
│   ├── index.html          # Story submission form
│   ├── stories.html        # Story browsing and management
│   └── newsletter.html     # Newsletter compilation view
│
├── static/                 # Static assets
│   ├── style.css           # Application styles
│   └── script.js           # Client-side JavaScript
│
└── doc/                    # Documentation
    ├── USER_GUIDE.md       # End-user documentation
    ├── API.md              # API reference
    ├── DEVELOPMENT.md      # This file
    ├── ARCHITECTURE.md     # System architecture
    └── AI_CONTEXT.md       # AI assistant context
```

### Key Files

**app.py** (268 lines)
- Flask application configuration
- All HTTP routes and API endpoints
- Request/response handling
- Database session management

**models.py** (89 lines)
- `Story` model - Main story data
- `StoryVersion` model - Version history
- Database relationships
- Serialization methods

**extractor.py** (107 lines)
- `StoryExtractor` class
- newspaper3k integration
- BeautifulSoup fallback
- Error handling

**templates/stories.html** (261 lines)
- Story display logic
- Edit/version control UI
- JavaScript for modal interactions
- Version history rendering

---

## Development Workflow

### Making Changes

1. **Create a feature branch:**
```bash
git checkout -b feature/your-feature-name
```

2. **Make your changes**

3. **Test locally:**
```bash
python app.py
# Test in browser at localhost:5000
```

4. **Commit changes:**
```bash
git add .
git commit -m "Description of changes"
```

5. **Push and create PR:**
```bash
git push origin feature/your-feature-name
```

### Code Style

Follow PEP 8 for Python code:
- 4 spaces for indentation
- Max line length: 88 characters (Black formatter standard)
- Docstrings for all functions and classes

**Recommended tools:**
```bash
pip install black flake8 pylint
black .  # Format code
flake8 .  # Lint code
```

### Git Commit Messages

Format:
```
Type: Brief description (50 chars or less)

More detailed explanation if needed (wrap at 72 characters).

- Bullet points for multiple changes
- Reference issues: #123

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

---

## Testing

### Manual Testing

**Test Story Submission:**
```bash
curl -X POST http://localhost:5000/api/submit \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com", "keywords": "test"}'
```

**Test Story Edit:**
```bash
curl -X PUT http://localhost:5000/api/story/1/edit \
  -H "Content-Type: application/json" \
  -d '{"title": "New Title"}'
```

**Test Version History:**
```bash
curl http://localhost:5000/api/story/1/versions
```

**Test Revert:**
```bash
curl -X POST http://localhost:5000/api/story/1/revert/1
```

### Automated Testing (Future)

Framework to add:
```bash
pip install pytest pytest-flask
```

Example test structure:
```python
# tests/test_api.py
def test_submit_story(client):
    response = client.post('/api/submit', json={
        'url': 'https://example.com',
        'keywords': 'test'
    })
    assert response.status_code == 201
    assert response.json['success'] == True
```

---

## Database Management

### Database Location

SQLite database: `instance/stories.db`

### Viewing the Database

Using SQLite CLI:
```bash
sqlite3 instance/stories.db
.tables
.schema stories
SELECT * FROM stories;
.exit
```

Using a GUI tool:
- DB Browser for SQLite (https://sqlitebrowser.org/)
- DBeaver
- DataGrip

### Database Migrations

Currently using Flask-SQLAlchemy's `db.create_all()`.

For production, consider Alembic for migrations:
```bash
pip install alembic
alembic init migrations
```

### Schema Changes

**Current process:**
1. Modify models in `models.py`
2. Delete `instance/stories.db`
3. Restart application (creates new schema)

**Production approach:**
1. Create Alembic migration
2. Test migration on staging
3. Run migration on production
4. Never delete production database

### Backup and Restore

**Backup:**
```bash
cp instance/stories.db backups/stories_$(date +%Y%m%d_%H%M%S).db
```

**Restore:**
```bash
cp backups/stories_YYYYMMDD_HHMMSS.db instance/stories.db
```

**Export to SQL:**
```bash
sqlite3 instance/stories.db .dump > backup.sql
```

**Import from SQL:**
```bash
sqlite3 new_database.db < backup.sql
```

---

## Adding New Features

### Adding a New API Endpoint

1. **Define the route in app.py:**
```python
@app.route('/api/your-endpoint', methods=['POST'])
def your_endpoint():
    try:
        data = request.get_json()
        # Your logic here
        return jsonify({'success': True, 'data': result})
    except Exception as e:
        return jsonify({'success': False, 'error': str(e)}), 500
```

2. **Update API documentation** (`doc/API.md`)

3. **Test the endpoint**

4. **Add frontend integration** (if needed)

### Adding a New Model Field

1. **Update models.py:**
```python
class Story(db.Model):
    # ... existing fields ...
    new_field = db.Column(db.String(200), nullable=True)
```

2. **Update `to_dict()` method:**
```python
def to_dict(self):
    return {
        # ... existing fields ...
        'new_field': self.new_field
    }
```

3. **Delete and recreate database** (development only)

4. **Update templates** to display new field

### Adding a New Page

1. **Create template** (`templates/your_page.html`):
```html
{% extends "base.html" %}
{% block title %}Your Page{% endblock %}
{% block content %}
<!-- Your content -->
{% endblock %}
```

2. **Add route** in `app.py`:
```python
@app.route('/your-page')
def your_page():
    return render_template('your_page.html')
```

3. **Update navigation** in `base.html`

### Adding CSS Styles

Add to `static/style.css`:
```css
/* Your Feature */
.your-class {
    /* styles */
}
```

### Adding JavaScript

Add to `static/script.js` or inline in template:
```javascript
function yourFunction() {
    // Your logic
}
```

---

## Debugging

### Flask Debug Mode

Already enabled in development:
```python
app.run(debug=True, host='0.0.0.0', port=5000)
```

Features:
- Auto-reload on code changes
- Detailed error pages
- Interactive debugger in browser

### Logging

Add logging to your code:
```python
import logging

logging.basicConfig(level=logging.DEBUG)
logger = logging.getLogger(__name__)

logger.debug('Debug message')
logger.info('Info message')
logger.error('Error message')
```

### Common Issues

**Issue: Database is locked**
- Close all connections
- Restart the application

**Issue: Port 5000 already in use**
```bash
# Find and kill process
lsof -ti:5000 | xargs kill -9
# Or use a different port
app.run(port=5001)
```

**Issue: Story extraction fails**
- Check URL accessibility
- Verify newspaper3k dependencies
- Check for JavaScript-heavy sites (not supported)

**Issue: Version history not showing**
- Ensure story has been edited at least once
- Check browser console for JavaScript errors
- Verify API endpoint returns data

### Browser DevTools

- **F12** - Open developer tools
- **Network tab** - Inspect API calls
- **Console tab** - View JavaScript errors
- **Application tab** - Check localStorage

---

## Deployment

### Production Checklist

- [ ] Disable debug mode (`debug=False`)
- [ ] Use production WSGI server (Gunicorn, uWSGI)
- [ ] Set secret key from environment variable
- [ ] Use PostgreSQL instead of SQLite
- [ ] Set up proper logging
- [ ] Configure HTTPS
- [ ] Add authentication if needed
- [ ] Set up backups
- [ ] Monitor error rates
- [ ] Add rate limiting

### Using Gunicorn

```bash
pip install gunicorn
gunicorn -w 4 -b 0.0.0.0:5000 app:app
```

### Using Docker

Create `Dockerfile`:
```dockerfile
FROM python:3.11-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY . .
EXPOSE 5000
CMD ["gunicorn", "-w", "4", "-b", "0.0.0.0:5000", "app:app"]
```

Build and run:
```bash
docker build -t story-manager .
docker run -p 5000:5000 -v $(pwd)/instance:/app/instance story-manager
```

### Environment Variables

Create `.env` file:
```
SECRET_KEY=your-secret-key-here
DATABASE_URL=postgresql://user:pass@localhost/storydb
FLASK_ENV=production
```

Load in app.py:
```python
from dotenv import load_dotenv
load_dotenv()

app.config['SECRET_KEY'] = os.environ.get('SECRET_KEY')
```

---

## Performance Optimization

### Database Indexing

Add indexes for frequently queried fields:
```python
class Story(db.Model):
    __table_args__ = (
        db.Index('idx_keywords', 'keywords'),
        db.Index('idx_created_at', 'created_at'),
    )
```

### Caching

Consider Redis for caching:
```bash
pip install flask-caching
```

```python
from flask_caching import Cache
cache = Cache(app, config={'CACHE_TYPE': 'redis'})

@app.route('/api/stories')
@cache.cached(timeout=60)
def api_stories():
    # ...
```

### Query Optimization

Use pagination for large datasets:
```python
page = request.args.get('page', 1, type=int)
per_page = 20
stories = Story.query.paginate(page=page, per_page=per_page)
```

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests (if applicable)
5. Update documentation
6. Submit a pull request

### Pull Request Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
How has this been tested?

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] No new warnings generated
```

---

## Resources

### Documentation
- Flask: https://flask.palletsprojects.com/
- SQLAlchemy: https://www.sqlalchemy.org/
- newspaper3k: https://newspaper.readthedocs.io/
- BeautifulSoup: https://www.crummy.com/software/BeautifulSoup/

### Tools
- Python: https://www.python.org/
- SQLite: https://www.sqlite.org/
- Git: https://git-scm.com/

---

**Version:** 2.0
**Last Updated:** October 2025
