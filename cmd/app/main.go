package main

import (
	"fmt"
	"log"
	"net/http"
	"project-app-portfolio-golang-claudio/config"
	"project-app-portfolio-golang-claudio/internal/handler"
	"project-app-portfolio-golang-claudio/internal/repository"
	"project-app-portfolio-golang-claudio/internal/service"
	"project-app-portfolio-golang-claudio/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	if err := logger.InitLogger(); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Log.Info("Starting Portfolio Application")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Log.Fatal("Failed to load config", zap.Error(err))
	}

	// Connect to database
	db, err := config.ConnectDB(cfg)
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	logger.Log.Info("Database connection established")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)
	projectService := service.NewProjectService(projectRepo, userRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	projectHandler := handler.NewProjectHandler(projectService)
	viewHandler := handler.NewViewHandler(userService, projectService)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// View Routes (HTML)
	r.Get("/", viewHandler.HomePage)
	r.Get("/projects", viewHandler.ProjectsPage)
	r.Get("/about", viewHandler.AboutPage)

	// API Routes (JSON)
	r.Route("/api/v1", func(r chi.Router) {
		// User routes
		r.Route("/users", func(r chi.Router) {
			r.Post("/", userHandler.CreateUser)
			r.Get("/", userHandler.GetAllUsers)
			r.Get("/{id}", userHandler.GetUserByID)
			r.Put("/{id}", userHandler.UpdateUser)
			r.Delete("/{id}", userHandler.DeleteUser)
		})

		// Project routes
		r.Route("/projects", func(r chi.Router) {
			r.Post("/", projectHandler.CreateProject)
			r.Get("/", projectHandler.GetAllProjects)
			r.Get("/{id}", projectHandler.GetProjectByID)
			r.Get("/user/{userId}", projectHandler.GetProjectsByUserID)
			r.Put("/{id}", projectHandler.UpdateProject)
			r.Delete("/{id}", projectHandler.DeleteProject)
		})
	})

	// Static files
	fileServer := http.FileServer(http.Dir("./static"))
	r.Handle("/static/*", http.StripPrefix("/static", fileServer))

	// Start server
	serverAddr := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)
	logger.Log.Info("Server starting", zap.String("address", serverAddr))
	logger.Log.Info("View routes available:")
	logger.Log.Info("  - Home: http://localhost:8080/")
	logger.Log.Info("  - Projects: http://localhost:8080/projects")
	logger.Log.Info("  - About: http://localhost:8080/about")
	logger.Log.Info("API routes available:")
	logger.Log.Info("  - Users API: http://localhost:8080/api/v1/users")
	logger.Log.Info("  - Projects API: http://localhost:8080/api/v1/projects")

	if err := http.ListenAndServe(serverAddr, r); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}