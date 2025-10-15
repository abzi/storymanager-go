// Handle story submission form
document.addEventListener('DOMContentLoaded', function() {
    const form = document.getElementById('storyForm');
    if (form) {
        form.addEventListener('submit', handleSubmit);
    }
});

async function handleSubmit(e) {
    e.preventDefault();

    const url = document.getElementById('url').value;
    const keywords = document.getElementById('keywords').value;
    const messageDiv = document.getElementById('message');
    const loadingDiv = document.getElementById('loading');

    // Show loading
    loadingDiv.style.display = 'block';
    messageDiv.style.display = 'none';

    try {
        const response = await fetch('/api/submit', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ url, keywords })
        });

        const data = await response.json();

        // Hide loading
        loadingDiv.style.display = 'none';

        // Show message
        messageDiv.style.display = 'block';

        if (data.success) {
            messageDiv.className = 'message success';
            messageDiv.innerHTML = `
                <strong>Success!</strong> Story extracted and saved successfully.
                <br><br>
                <strong>Title:</strong> ${data.story.title || 'N/A'}
                <br>
                <a href="/stories" class="btn btn-primary" style="margin-top: 1rem;">View All Stories</a>
            `;

            // Reset form
            document.getElementById('storyForm').reset();
        } else {
            messageDiv.className = 'message error';
            messageDiv.innerHTML = `<strong>Error:</strong> ${data.error}`;
        }
    } catch (error) {
        loadingDiv.style.display = 'none';
        messageDiv.style.display = 'block';
        messageDiv.className = 'message error';
        messageDiv.innerHTML = `<strong>Error:</strong> Failed to submit story. ${error.message}`;
    }
}
