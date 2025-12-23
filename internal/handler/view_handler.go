package handler

import (
	"html/template"
	"net/http"
	"project-app-portfolio-golang-claudio/internal/service"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/pkg/logger"
	"go.uber.org/zap"
)

type ViewHandler struct {
	userService    service.UserService
	projectService service.ProjectService
	templates      *template.Template
}

func NewViewHandler(userService service.UserService, projectService service.ProjectService) *ViewHandler {
	// Parse all templates
	templates := template.Must(template.ParseGlob("templates/**/*.html"))
	
	return &ViewHandler{
		userService:    userService,
		projectService: projectService,
		templates:      templates,
	}
}

type PageData struct {
	Title    string
	User     interface{}
	Projects interface{}
}

// HomePage renders the home page
func (h *ViewHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	// Get first user (untuk demo)
	users, err := h.userService.GetAllUsers(r.Context())
	var user interface{}
	if err == nil && len(users) > 0 {
		user = users[0]
	}

	// Get recent projects (limit 6)
	projects, err := h.projectService.GetAllProjects(r.Context())
	if err != nil {
		logger.Log.Error("failed to get projects", zap.Error(err))
		projects = []dto.ProjectResponse{}
	}

	// Limit to 6 projects for home page
	if len(projects) > 6 {
		projects = projects[:6]
	}

	data := PageData{
		Title:    "Home",
		User:     user,
		Projects: projects,
	}

	if err := h.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		logger.Log.Error("failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// ProjectsPage renders the projects page
func (h *ViewHandler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectService.GetAllProjects(r.Context())
	if err != nil {
		logger.Log.Error("failed to get projects", zap.Error(err))
		projects = []dto.ProjectResponse{}
	}

	data := PageData{
		Title:    "Projects",
		Projects: projects,
	}

	if err := h.templates.ExecuteTemplate(w, "projects.html", data); err != nil {
		logger.Log.Error("failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// AboutPage renders the about page
func (h *ViewHandler) AboutPage(w http.ResponseWriter, r *http.Request) {
	// Get first user (untuk demo)
	users, err := h.userService.GetAllUsers(r.Context())
	var user interface{}
	if err == nil && len(users) > 0 {
		user = users[0]
	}

	data := PageData{
		Title: "About",
		User:  user,
	}

	if err := h.templates.ExecuteTemplate(w, "about.html", data); err != nil {
		logger.Log.Error("failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
