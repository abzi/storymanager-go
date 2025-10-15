# Story Manager - User Guide

## Table of Contents
1. [Getting Started](#getting-started)
2. [Submitting Stories](#submitting-stories)
3. [Viewing Stories](#viewing-stories)
4. [Editing Stories](#editing-stories)
5. [Version History](#version-history)
6. [Creating Newsletters](#creating-newsletters)
7. [Search and Filter](#search-and-filter)
8. [Tips and Best Practices](#tips-and-best-practices)

---

## Getting Started

### Starting the Application

The easiest way to start Story Manager is using the provided script:

```bash
./run.sh
```

Or manually:

```bash
source venv/bin/activate
python app.py
```

The application will be available at: **http://localhost:5000**

### Navigation

The application has three main sections accessible from the navigation bar:
- **Submit Story** - Add new stories from URLs
- **View Stories** - Browse and manage your story collection
- **Newsletter** - Compile selected stories into a newsletter

---

## Submitting Stories

### How to Submit a Story

1. Navigate to the **Submit Story** page (home page)
2. Enter the URL of the article/story you want to save
3. Add keywords (comma-separated) to help categorize the story
4. Click **Extract & Save Story**

### What Gets Extracted

The system automatically extracts:
- **Title** - The article's headline
- **Author** - The article's author (if available)
- **Content** - The main text of the article
- **Summary** - A condensed version of the content
- **Publish Date** - When the article was originally published (if available)

### Keywords

Keywords help you:
- Organize stories by topic
- Search for related stories
- Filter your collection

**Example keywords:** `technology, AI, machine learning, research`

### Supported Sources

The Story Manager works with most news sites and blogs. It uses two extraction methods:
1. **newspaper3k** - Primary extraction method for articles
2. **BeautifulSoup** - Fallback method for sites that newspaper3k can't parse

---

## Viewing Stories

### Story Cards

Each story is displayed as a card showing:
- **Title** - The story headline
- **Author** - Who wrote it (if known)
- **Summary** - A brief preview (up to 200 characters)
- **Keywords** - Topic tags
- **Date Added** - When you saved it

### Story Actions

Each story card has action buttons:
- **View Original** - Opens the original article in a new tab
- **View Details** - Opens the full story in a modal window
- **Delete** - Removes the story from your collection

### Selecting Stories

Use the checkbox in the top-right corner of each story card to select it for newsletter compilation.

---

## Editing Stories

### Opening the Editor

1. Click **View Details** on any story card
2. In the modal that opens, click the **Edit** button in the top right

### What You Can Edit

All story fields are editable:
- **Title** - Modify or improve the headline
- **Author** - Add or correct author information
- **Keywords** - Update topic tags
- **Summary** - Write a better summary
- **Content** - Edit the main text (useful for corrections or additions)

### Saving Edits

1. Make your changes in the edit form
2. Click **Save** to commit the changes
3. Click **Cancel** to discard changes

**Important:** Every time you save edits, the previous version is automatically saved to version history.

---

## Version History

### Understanding Versions

Every story starts at **Version 1**. Each time you edit and save:
- The current content is saved as a historical version
- The version number increments
- All previous versions are preserved

### Viewing Version History

1. Open a story in **View Details** mode
2. Scroll to the bottom of the modal
3. The **Version History** section shows all previous versions

### Version Information

Each version shows:
- **Version Number** - Sequential version identifier
- **Timestamp** - When this version was created
- **Title** - The title at this version
- **Author** - The author at this version
- **Summary** - A preview of the content

### Reverting to Previous Versions

1. Find the version you want to restore in the version history
2. Click **Revert to this version**
3. Confirm the action

**Note:** Reverting creates a new version with the old content. The history is never deleted.

### Version Badges

- **Current** (green badge) - The currently active version
- Version cards with the revert button - Historical versions

---

## Creating Newsletters

### Selecting Stories

1. Go to **View Stories**
2. Check the boxes on the story cards you want to include
3. Click **Create Newsletter from Selected** at the bottom

### Newsletter Features

The newsletter view shows:
- Professional formatting
- Story numbering
- Author attribution
- Keywords for each story
- Links to original articles
- Generation timestamp

### Exporting Newsletters

**Print to PDF:**
1. Click **Print / Save as PDF**
2. Use your browser's print dialog
3. Select "Save as PDF" as the destination

**Copy HTML:**
1. Click **Copy HTML**
2. The newsletter HTML is copied to clipboard
3. Paste into email clients or other applications

---

## Search and Filter

### Search Bar

Located at the top of the **View Stories** page:
- Enter keywords or title text
- Click **Search**
- Results update automatically

### Search Behavior

The search looks for matches in:
- Story titles
- Keywords

### Clearing Search

Click the **Clear** button to return to viewing all stories.

---

## Tips and Best Practices

### Keyword Strategy

**Good keywords:**
- Specific topics: `machine-learning`, `climate-change`
- Categories: `news`, `tutorial`, `opinion`
- Sources: `NYTimes`, `TechCrunch`

**Avoid:**
- Too generic: `article`, `story`
- Too specific: `published-on-tuesday`

### When to Edit Stories

Consider editing when:
- The extracted title is incomplete or unclear
- Author information is missing
- The summary doesn't capture the main points
- You want to add notes or context
- OCR or extraction errors need correction

### Using Version History

Version history is useful for:
- **Undoing mistakes** - Revert if you made an error
- **Tracking changes** - See how your understanding evolved
- **A/B testing summaries** - Try different summaries and compare
- **Collaboration** - Track who changed what (when multi-user)

### Newsletter Best Practices

**For better newsletters:**
1. Select stories on related themes
2. Order stories logically (manually reorder if needed)
3. Ensure summaries are clear and concise
4. Check that keywords accurately represent content
5. Review before exporting

### Database Backup

Your stories are stored in `instance/stories.db`. To backup:

```bash
cp instance/stories.db instance/stories.db.backup
```

To restore:

```bash
cp instance/stories.db.backup instance/stories.db
```

### Performance Tips

- The application can handle thousands of stories
- Search is instant even with large collections
- Consider periodic cleanup of old/irrelevant stories
- Version history adds minimal overhead

---

## Troubleshooting

### Story Extraction Failed

**Possible causes:**
- URL is behind a paywall
- Site uses heavy JavaScript (not supported)
- Site blocks automated access

**Solutions:**
- Try a different source for the same story
- Copy/paste the content manually (use edit feature)

### Edit Not Saving

**Check:**
- All fields contain valid data
- You clicked "Save" not "Cancel"
- No browser errors in console (F12)

### Version History Empty

Version history only appears after the **first edit**. New stories start with no history.

### Search Not Working

**Verify:**
- Search terms match keywords or title text
- Spelling is correct
- Click "Search" button (not just typing)

---

## Keyboard Shortcuts

While not officially implemented, standard browser shortcuts work:
- **Ctrl/Cmd + F** - Browser find in page
- **Escape** - Close modals
- **Tab** - Navigate between form fields

---

## Getting Help

For issues or questions:
1. Check this user guide
2. Review the API documentation (for technical users)
3. Check the project repository issues: https://github.com/abzi/storymanager/issues
4. Contact the development team

---

**Version:** 2.0
**Last Updated:** October 2025
