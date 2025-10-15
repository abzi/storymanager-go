# Story Manager - API Documentation

## Table of Contents
1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Base URL](#base-url)
4. [Endpoints](#endpoints)
5. [Data Models](#data-models)
6. [Error Handling](#error-handling)
7. [Examples](#examples)

---

## Overview

Story Manager provides a RESTful API for managing stories, version history, and newsletters. All endpoints return JSON responses.

### API Version
- **Current Version:** 2.0
- **Base Path:** `/api`

---

## Authentication

Currently, the API does not require authentication. This is suitable for local/personal use.

**Future considerations:**
- API keys for multi-user scenarios
- OAuth integration
- Rate limiting

---

## Base URL

```
http://localhost:5000
```

For production deployments, replace with your domain.

---

## Endpoints

### Story Management

#### Submit a New Story
```
POST /api/submit
```

Submits a URL for story extraction and saves it to the database.

**Request Body:**
```json
{
  "url": "string (required)",
  "keywords": "string (optional, comma-separated)"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "Story added successfully",
  "story": {
    "id": 1,
    "url": "https://example.com",
    "title": "Example Domain",
    "author": null,
    "content": "...",
    "summary": "...",
    "publish_date": null,
    "created_at": "2025-10-15T06:37:35.329193",
    "updated_at": "2025-10-15T06:37:35.329202",
    "keywords": ["test", "version", "demo"],
    "version_number": 1
  }
}
```

**Error Response:** `409 Conflict`
```json
{
  "success": false,
  "error": "Story already exists",
  "story_id": 1
}
```

---

#### Get All Stories
```
GET /api/stories
```

Retrieves all stories, optionally filtered by search query.

**Query Parameters:**
- `search` (optional) - Search term to filter by keywords or title

**Response:** `200 OK`
```json
{
  "success": true,
  "stories": [
    {
      "id": 1,
      "url": "https://example.com",
      "title": "Example Domain",
      "author": null,
      "content": "...",
      "summary": "...",
      "publish_date": null,
      "created_at": "2025-10-15T06:37:35.329193",
      "updated_at": "2025-10-15T06:37:35.329202",
      "keywords": ["test", "version", "demo"],
      "version_number": 1
    }
  ]
}
```

---

#### Get Single Story
```
GET /api/story/<story_id>
```

Retrieves a specific story by ID.

**Path Parameters:**
- `story_id` (integer, required) - The story ID

**Response:** `200 OK`
```json
{
  "success": true,
  "story": {
    "id": 1,
    "url": "https://example.com",
    "title": "Example Domain",
    "author": null,
    "content": "...",
    "summary": "...",
    "publish_date": null,
    "created_at": "2025-10-15T06:37:35.329193",
    "updated_at": "2025-10-15T06:37:35.329202",
    "keywords": ["test", "version", "demo"],
    "version_number": 1
  }
}
```

**Error Response:** `404 Not Found`

---

#### Edit Story
```
PUT /api/story/<story_id>/edit
```

Edits a story and creates a version snapshot of the previous state.

**Path Parameters:**
- `story_id` (integer, required) - The story ID

**Request Body:**
```json
{
  "title": "string (optional)",
  "author": "string (optional)",
  "content": "string (optional)",
  "summary": "string (optional)",
  "keywords": "string (optional)"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Story updated successfully",
  "story": {
    "id": 1,
    "url": "https://example.com",
    "title": "Updated Title",
    "author": "New Author",
    "content": "...",
    "summary": "...",
    "publish_date": null,
    "created_at": "2025-10-15T06:37:35.329193",
    "updated_at": "2025-10-15T06:38:32.938517",
    "keywords": ["test", "version", "demo", "edited"],
    "version_number": 2
  }
}
```

**Notes:**
- Only fields included in the request body will be updated
- The previous version is automatically saved to version history
- Version number increments automatically
- `updated_at` timestamp is updated

---

#### Delete Story
```
DELETE /api/delete/<story_id>
```

Deletes a story and all its version history.

**Path Parameters:**
- `story_id` (integer, required) - The story ID

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Story deleted successfully"
}
```

**Error Response:** `500 Internal Server Error`

---

### Version Control

#### Get Version History
```
GET /api/story/<story_id>/versions
```

Retrieves all historical versions of a story.

**Path Parameters:**
- `story_id` (integer, required) - The story ID

**Response:** `200 OK`
```json
{
  "success": true,
  "current_version": 2,
  "versions": [
    {
      "id": 1,
      "story_id": 1,
      "version_number": 1,
      "title": "Example Domain",
      "author": null,
      "content": "...",
      "summary": "...",
      "keywords": ["test", "version", "demo"],
      "created_at": "2025-10-15T06:38:32.938059"
    }
  ]
}
```

**Notes:**
- Versions are returned in descending order (newest first)
- The current version is not included in the versions array
- Empty array if no edits have been made

---

#### Revert to Previous Version
```
POST /api/story/<story_id>/revert/<version_number>
```

Reverts a story to a previous version, creating a new version with the old content.

**Path Parameters:**
- `story_id` (integer, required) - The story ID
- `version_number` (integer, required) - The version to revert to

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Story reverted to version 1",
  "story": {
    "id": 1,
    "url": "https://example.com",
    "title": "Example Domain",
    "author": null,
    "content": "...",
    "summary": "...",
    "publish_date": null,
    "created_at": "2025-10-15T06:37:35.329193",
    "updated_at": "2025-10-15T06:38:42.854023",
    "keywords": ["test", "version", "demo"],
    "version_number": 3
  }
}
```

**Notes:**
- Creates a snapshot of the current state before reverting
- Version number increments (reverting does not decrease version number)
- All field values are restored from the specified version
- `updated_at` timestamp is updated

**Error Response:** `404 Not Found` (if version doesn't exist)

---

## Data Models

### Story

```typescript
{
  id: number;                    // Primary key
  url: string;                   // Original article URL (unique)
  title: string | null;          // Story title
  author: string | null;         // Author name
  content: string | null;        // Full article text
  summary: string | null;        // Article summary
  publish_date: string | null;   // ISO 8601 datetime (when article was published)
  created_at: string;            // ISO 8601 datetime (when saved to system)
  updated_at: string;            // ISO 8601 datetime (last edit time)
  keywords: string[];            // Array of keyword strings
  version_number: number;        // Current version (starts at 1)
}
```

### StoryVersion

```typescript
{
  id: number;                    // Primary key
  story_id: number;              // Foreign key to Story
  version_number: number;        // Version identifier
  title: string | null;          // Title at this version
  author: string | null;         // Author at this version
  content: string | null;        // Content at this version
  summary: string | null;        // Summary at this version
  keywords: string[];            // Keywords at this version
  created_at: string;            // ISO 8601 datetime (when version was created)
}
```

---

## Error Handling

### Standard Error Response

```json
{
  "success": false,
  "error": "Error message description"
}
```

### HTTP Status Codes

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists
- `500 Internal Server Error` - Server error

---

## Examples

### Example 1: Submit and Edit a Story

**Step 1: Submit a story**
```bash
curl -X POST http://localhost:5000/api/submit \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/article",
    "keywords": "technology, news"
  }'
```

**Step 2: Edit the story**
```bash
curl -X PUT http://localhost:5000/api/story/1/edit \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "summary": "New summary text"
  }'
```

**Step 3: View version history**
```bash
curl http://localhost:5000/api/story/1/versions
```

---

### Example 2: Revert Changes

**Step 1: Get current story state**
```bash
curl http://localhost:5000/api/story/1
```

**Step 2: Revert to version 1**
```bash
curl -X POST http://localhost:5000/api/story/1/revert/1
```

**Step 3: Confirm reversion**
```bash
curl http://localhost:5000/api/story/1
# version_number should be incremented, content should match version 1
```

---

### Example 3: Search Stories

**Search by keyword:**
```bash
curl "http://localhost:5000/api/stories?search=technology"
```

**Get all stories:**
```bash
curl http://localhost:5000/api/stories
```

---

### Example 4: Python Client

```python
import requests

BASE_URL = "http://localhost:5000"

# Submit a story
response = requests.post(f"{BASE_URL}/api/submit", json={
    "url": "https://example.com/article",
    "keywords": "python, tutorial"
})
story = response.json()["story"]
story_id = story["id"]

# Edit the story
requests.put(f"{BASE_URL}/api/story/{story_id}/edit", json={
    "title": "Python Tutorial - Edited",
    "author": "John Doe"
})

# Get version history
versions = requests.get(f"{BASE_URL}/api/story/{story_id}/versions").json()
print(f"Story has {len(versions['versions'])} previous versions")

# Revert if needed
if versions["versions"]:
    first_version = versions["versions"][-1]["version_number"]
    requests.post(f"{BASE_URL}/api/story/{story_id}/revert/{first_version}")
```

---

### Example 5: JavaScript/Fetch

```javascript
const BASE_URL = 'http://localhost:5000';

// Submit a story
async function submitStory(url, keywords) {
  const response = await fetch(`${BASE_URL}/api/submit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url, keywords })
  });
  return await response.json();
}

// Edit a story
async function editStory(storyId, updates) {
  const response = await fetch(`${BASE_URL}/api/story/${storyId}/edit`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(updates)
  });
  return await response.json();
}

// Get version history
async function getVersions(storyId) {
  const response = await fetch(`${BASE_URL}/api/story/${storyId}/versions`);
  return await response.json();
}

// Usage
const story = await submitStory('https://example.com', 'tech, news');
await editStory(story.story.id, { title: 'New Title' });
const versions = await getVersions(story.story.id);
console.log(versions);
```

---

## Rate Limiting

Currently not implemented. For production use, consider adding rate limiting to prevent abuse.

**Recommended limits:**
- 100 requests per minute per IP
- 1000 story submissions per day per IP

---

## Changelog

### Version 2.0
- Added story editing endpoint (`PUT /api/story/<id>/edit`)
- Added version history endpoint (`GET /api/story/<id>/versions`)
- Added revert endpoint (`POST /api/story/<id>/revert/<version>`)
- Added `version_number` and `updated_at` fields to Story model
- Automatic version snapshots on edits

### Version 1.0
- Initial API release
- Story submission (`POST /api/submit`)
- Story retrieval (`GET /api/stories`, `GET /api/story/<id>`)
- Story deletion (`DELETE /api/delete/<id>`)
- Search functionality

---

**API Version:** 2.0
**Last Updated:** October 2025
