# Listmonk Integration Guide

## Overview

Story Manager now includes full integration with [Listmonk](https://listmonk.app), an open-source newsletter and mailing list manager. This integration allows you to send your curated story collections directly to your subscribers via email campaigns.

**Version:** 3.0
**Added:** October 2025

---

## Table of Contents

1. [Features](#features)
2. [Prerequisites](#prerequisites)
3. [Setup Instructions](#setup-instructions)
4. [Configuration](#configuration)
5. [Usage](#usage)
6. [API Endpoints](#api-endpoints)
7. [Database Schema](#database-schema)
8. [Troubleshooting](#troubleshooting)
9. [Advanced Usage](#advanced-usage)

---

## Features

### What's New

- **Direct Newsletter Sending**: Send newsletters directly from Story Manager to Listmonk
- **Campaign Management**: Create campaigns as drafts or send immediately
- **Template Support**: Use your existing Listmonk templates
- **Mailing List Integration**: Select from your configured mailing lists
- **Campaign Tracking**: Track all sent newsletters in the database
- **Flexible Configuration**: Store Listmonk credentials and defaults

### Capabilities

- Create and send email campaigns via Listmonk API
- Compile stories into HTML newsletter format
- Select specific mailing lists for each campaign
- Use custom templates from Listmonk
- Create campaigns as drafts for review
- Send campaigns immediately
- Track campaign status and history

---

## Prerequisites

### Required

1. **Listmonk Server**: A running Listmonk instance (v2.0+)
   - Can be local (http://localhost:9000) or remote
   - Must be accessible from Story Manager

2. **Listmonk API Credentials**:
   - API username
   - API token/password
   - Configured in Listmonk Settings → Users

3. **Mailing List**: At least one mailing list created in Listmonk

### Optional

- Custom email templates in Listmonk
- Multiple mailing lists for different audiences

---

## Setup Instructions

### Step 1: Install/Update Story Manager

The Listmonk integration is included in Story Manager v3.0. No additional packages are required beyond the standard dependencies.

```bash
# If starting fresh or updating
pip install -r requirements.txt
```

### Step 2: Run Database Migration

The new database models need to be created:

```bash
# Delete old database (DEVELOPMENT ONLY - will lose data!)
rm instance/stories.db

# Restart the application to create new tables
python app.py
```

**For Production**: Use proper database migrations (Alembic) to preserve data.

### Step 3: Configure Listmonk in Story Manager

1. Start Story Manager:
   ```bash
   python app.py
   ```

2. Navigate to **Settings** in the web interface

3. Enter your Listmonk configuration:
   - **Listmonk Server URL**: `http://localhost:9000` (or your server URL)
   - **API Username**: Your Listmonk API username
   - **API Token**: Your Listmonk API token
   - **Default List ID** (optional): Default mailing list
   - **Default Template ID** (optional): Default email template
   - **Default From Email** (optional): Default sender address

4. Click **Test Connection** to verify

5. Click **Save Configuration**

---

## Configuration

### Settings Page

Access via the **Settings** link in the navigation menu.

#### Required Fields

| Field | Description | Example |
|-------|-------------|---------|
| Listmonk Server URL | Base URL of your Listmonk instance | `http://localhost:9000` |
| API Username | Listmonk API user | `admin` |
| API Token | API password/token | `your-secret-token` |

#### Optional Fields

| Field | Description | Example |
|-------|-------------|---------|
| Default List ID | Mailing list to use by default | `1` |
| Default Template ID | Email template to use by default | `1` |
| Default From Email | Sender email address | `Newsletter <noreply@example.com>` |

### Getting Listmonk API Credentials

1. Open your Listmonk admin interface
2. Go to **Settings** → **Users**
3. Create a new user or use existing:
   - **Type**: API User
   - **Username**: e.g., `story-manager`
   - **Password**: Strong password (this is your API token)
4. Note the username and password
5. Enter them in Story Manager settings

---

## Usage

### Sending a Newsletter

1. **Go to Newsletter Page**:
   - Navigate to **Newsletter** from the main menu
   - All stories will be displayed by default
   - Or select specific stories from the Stories page

2. **Click "Send via Listmonk"** button

3. **Fill in Campaign Details**:
   - **Campaign Name**: Internal name for tracking
   - **Email Subject**: Subject line subscribers will see
   - **Mailing List**: Select target list
   - **Template** (optional): Select Listmonk template
   - **From Email** (optional): Override default sender

4. **Choose Action**:
   - **Create as Draft**: Create campaign in Listmonk for review
   - **Create & Send Now**: Create and immediately send campaign

### Workflow Example

```
1. Submit stories from various URLs
2. Review and edit stories
3. Go to Newsletter page
4. Click "Send via Listmonk"
5. Configure campaign settings
6. Click "Create & Send Now"
7. Newsletter is sent to subscribers!
```

### Viewing Campaign History

Currently, campaigns are tracked in the database. Future versions will include a campaigns page to view history and status.

To view via API:
```bash
curl http://localhost:5000/api/newsletters
```

---

## API Endpoints

### Configuration Endpoints

#### Get Listmonk Configuration
```http
GET /api/listmonk/config
```

**Response:**
```json
{
  "success": true,
  "config": {
    "id": 1,
    "listmonk_url": "http://localhost:9000",
    "api_username": "admin",
    "default_list_id": 1,
    "default_template_id": 1,
    "default_from_email": "Newsletter <noreply@example.com>"
  }
}
```

#### Save Listmonk Configuration
```http
POST /api/listmonk/config
Content-Type: application/json

{
  "listmonk_url": "http://localhost:9000",
  "api_username": "admin",
  "api_token": "your-secret-token",
  "default_list_id": 1,
  "default_template_id": 1,
  "default_from_email": "Newsletter <noreply@example.com>"
}
```

#### Test Connection
```http
POST /api/listmonk/test
```

### Listmonk Data Endpoints

#### Get Mailing Lists
```http
GET /api/listmonk/lists
```

Returns all mailing lists from Listmonk.

#### Get Templates
```http
GET /api/listmonk/templates
```

Returns all email templates from Listmonk.

### Newsletter Endpoints

#### Create Newsletter Campaign
```http
POST /api/newsletter/create
Content-Type: application/json

{
  "name": "Monthly Newsletter - January 2025",
  "subject": "Your Story Collection for January",
  "story_ids": [1, 2, 3],
  "list_id": 1,
  "template_id": 1,
  "from_email": "Newsletter <noreply@example.com>"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Newsletter created successfully",
  "newsletter": {
    "id": 1,
    "name": "Monthly Newsletter - January 2025",
    "subject": "Your Story Collection for January",
    "status": "draft",
    "listmonk_campaign_id": 123,
    "story_count": 3
  },
  "listmonk_campaign": {
    "id": 123,
    "created_at": "2025-10-15T12:00:00Z",
    "status": "draft"
  }
}
```

#### Send Newsletter
```http
POST /api/newsletter/<newsletter_id>/send
```

Starts a campaign in Listmonk (changes status from draft to running).

#### Get All Newsletters
```http
GET /api/newsletters
```

Returns all newsletters created in Story Manager.

#### Get Specific Newsletter
```http
GET /api/newsletter/<newsletter_id>
```

#### Update Newsletter Status
```http
PUT /api/newsletter/<newsletter_id>/status
Content-Type: application/json

{
  "status": "paused"
}
```

Valid statuses: `draft`, `scheduled`, `running`, `paused`, `cancelled`

---

## Database Schema

### New Tables

#### listmonk_config

Stores Listmonk connection settings.

| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary key |
| listmonk_url | VARCHAR(500) | Listmonk server URL |
| api_username | VARCHAR(200) | API username |
| api_token | VARCHAR(500) | API token (encrypted in production) |
| default_list_id | INTEGER | Default mailing list |
| default_template_id | INTEGER | Default template |
| default_from_email | VARCHAR(200) | Default sender email |
| created_at | DATETIME | Creation timestamp |
| updated_at | DATETIME | Last update timestamp |

#### newsletters

Tracks campaigns sent via Listmonk.

| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary key |
| name | VARCHAR(500) | Campaign name |
| subject | VARCHAR(500) | Email subject |
| listmonk_campaign_id | INTEGER | Listmonk campaign ID |
| listmonk_list_id | INTEGER | Mailing list used |
| template_id | INTEGER | Template used |
| status | VARCHAR(50) | Campaign status |
| from_email | VARCHAR(200) | Sender email |
| content_type | VARCHAR(50) | Content type (richtext/html/plain) |
| created_at | DATETIME | Creation timestamp |
| sent_at | DATETIME | Send timestamp |

#### newsletter_stories (association table)

Many-to-many relationship between newsletters and stories.

| Column | Type | Description |
|--------|------|-------------|
| newsletter_id | INTEGER | Foreign key to newsletters |
| story_id | INTEGER | Foreign key to stories |

### Relationships

```
Newsletter ←→ Story (many-to-many via newsletter_stories)
Newsletter → ListmonkConfig (one-to-one reference)
```

---

## Troubleshooting

### Common Issues

#### "Listmonk not configured" Error

**Cause**: No configuration saved in settings
**Solution**: Go to Settings page and configure Listmonk

#### "Connection test failed" Error

**Possible causes**:
1. Listmonk server not running
2. Incorrect URL (check port number)
3. Invalid credentials
4. Network/firewall blocking connection

**Solutions**:
1. Verify Listmonk is running: `http://localhost:9000`
2. Check URL format: `http://localhost:9000` (no trailing slash)
3. Verify credentials in Listmonk admin
4. Check firewall/network settings

#### "Failed to create newsletter" Error

**Possible causes**:
1. No stories selected
2. Invalid list ID
3. Missing required fields

**Solutions**:
1. Ensure stories are selected before going to newsletter page
2. Verify mailing list exists in Listmonk
3. Fill in all required fields (name, subject, list)

#### Newsletter Created but Not Sent

**Cause**: Campaign created as draft
**Solution**: This is expected behavior for "Create as Draft" button. Log into Listmonk to review and send manually, or use "Create & Send Now" button.

### Debug Mode

Enable Flask debug mode for detailed error messages:

```python
# In app.py
app.run(debug=True)
```

### Check Listmonk Logs

If issues persist, check Listmonk server logs:

```bash
# Docker
docker logs listmonk

# System service
journalctl -u listmonk
```

---

## Advanced Usage

### Custom Templates

Create custom email templates in Listmonk:

1. Go to Listmonk → **Campaigns** → **Templates**
2. Create new template with placeholders
3. Use template variables for dynamic content
4. Note the template ID
5. Set as default in Story Manager settings

### Multiple Mailing Lists

Send different newsletters to different audiences:

1. Create multiple lists in Listmonk
2. When creating newsletter, select appropriate list
3. Track which stories go to which lists

### Campaign Scheduling

Currently, Story Manager creates campaigns as:
- **Draft**: For manual review and scheduled sending in Listmonk
- **Running**: For immediate sending

For scheduled campaigns:
1. Create as draft in Story Manager
2. Open Listmonk admin
3. Schedule campaign for future date/time

### HTML Customization

The newsletter HTML is compiled in `listmonk_service.py:compile_stories_to_html()`.

To customize the HTML format:

```python
# In listmonk_service.py
@staticmethod
def compile_stories_to_html(stories: List[Dict]) -> str:
    # Customize HTML structure here
    # Add your own CSS, formatting, etc.
    pass
```

### Bulk Operations

Send newsletters programmatically:

```python
import requests

# Create newsletter
response = requests.post('http://localhost:5000/api/newsletter/create', json={
    'name': 'Automated Newsletter',
    'subject': 'Weekly Digest',
    'story_ids': [1, 2, 3, 4, 5],
    'list_id': 1
})

newsletter_id = response.json()['newsletter']['id']

# Send immediately
requests.post(f'http://localhost:5000/api/newsletter/{newsletter_id}/send')
```

---

## Security Considerations

### Production Deployment

For production use:

1. **Encrypt API Tokens**: The API token is stored in plain text. Implement encryption:
   ```python
   from cryptography.fernet import Fernet
   # Encrypt tokens before storing
   ```

2. **Use Environment Variables**:
   ```bash
   export LISTMONK_URL="http://localhost:9000"
   export LISTMONK_USERNAME="admin"
   export LISTMONK_API_TOKEN="secret"
   ```

3. **Enable HTTPS**: Use SSL/TLS for both Story Manager and Listmonk

4. **Restrict Access**: Add authentication to Story Manager

5. **Rate Limiting**: Implement rate limiting on API endpoints

6. **Input Validation**: Already implemented, but verify for your use case

### Best Practices

- Rotate API tokens regularly
- Use separate API users for different services
- Monitor campaign sending limits
- Back up newsletter data regularly
- Test campaigns with small lists first

---

## Architecture

### Component Overview

```
┌─────────────────┐
│  Story Manager  │
│   (Flask App)   │
└────────┬────────┘
         │
         ├─→ listmonk_service.py (API Client)
         │   └─→ HTTP Requests (BasicAuth)
         │
         ├─→ models.py (Database)
         │   ├─→ ListmonkConfig
         │   ├─→ Newsletter
         │   └─→ newsletter_stories
         │
         └─→ templates/
             ├─→ settings.html (Config UI)
             └─→ newsletter.html (Send UI)

         ↓ API Calls

┌─────────────────┐
│   Listmonk      │
│   Server        │
└─────────────────┘
```

### Data Flow

1. **Configuration**:
   ```
   User → Settings Page → /api/listmonk/config → Database
   ```

2. **Newsletter Creation**:
   ```
   User → Newsletter Page → Select Stories → Send Modal
   → /api/newsletter/create → listmonk_service.py
   → Listmonk API → Campaign Created
   → Database (newsletters table)
   ```

3. **Newsletter Sending**:
   ```
   /api/newsletter/{id}/send → listmonk_service.py
   → PUT /api/campaigns/{id}/status → Listmonk
   → Status: running → Email sent to subscribers
   ```

---

## Future Enhancements

Planned features for future versions:

- [ ] Campaigns history page in UI
- [ ] Campaign analytics dashboard
- [ ] Subscriber management from Story Manager
- [ ] Template creation/editing in Story Manager
- [ ] Scheduled campaign sending
- [ ] A/B testing support
- [ ] Newsletter preview before sending
- [ ] Bulk campaign operations
- [ ] Export campaign reports
- [ ] Webhook integration for campaign events

---

## Support

### Resources

- **Listmonk Documentation**: https://listmonk.app/docs/
- **Listmonk API Docs**: https://listmonk.app/docs/apis/apis/
- **Story Manager Docs**: See `/doc` folder

### Getting Help

1. Check this documentation
2. Review Listmonk documentation
3. Check application logs
4. Open GitHub issue (if applicable)

---

**Version:** 3.0
**Last Updated:** October 2025
**Contributors:** Story Manager Team
