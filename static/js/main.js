async function loadProjects() {
    try {
        const response = await fetch('/api/v1/projects');
        const data = await response.json();
        
        if (data.status === 'success') {
            displayProjects(data.data);
        }
    } catch (error) {
        console.error('Error loading projects:', error);
    }
}

function displayProjects(projects) {
    const container = document.getElementById('projects-container');
    if (!container) return;
    
    if (projects.length === 0) {
        container.innerHTML = '<p class="empty-state">No projects available.</p>';
        return;
    }
    
    container.innerHTML = projects.map(project => `
        <div class="project-card">
            ${project.image_url ? `<img src="${project.image_url}" alt="${project.title}">` : ''}
            <div class="project-info">
                <h3>${project.title}</h3>
                <p>${project.description}</p>
                <div class="tech-stack">
                    <strong>Tech:</strong> ${project.tech_stack}
                </div>
                <div class="project-links">
                    ${project.github_url ? `<a href="${project.github_url}" target="_blank">GitHub</a>` : ''}
                    ${project.project_url ? `<a href="${project.project_url}" target="_blank">Live Demo</a>` : ''}
                </div>
            </div>
        </div>
    `).join('');
}

// Initialize on page load
document.addEventListener('DOMContentLoaded', () => {
    console.log('Portfolio app loaded');
    
    // Load projects if on projects page
    if (document.getElementById('projects-container')) {
        loadProjects();
    }
});