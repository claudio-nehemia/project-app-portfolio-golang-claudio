package service

import (
	"context"
	"fmt"
	"time"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/internal/model"
	"project-app-portfolio-golang-claudio/internal/repository"
	"project-app-portfolio-golang-claudio/internal/util"
	"project-app-portfolio-golang-claudio/pkg/logger"
	"go.uber.org/zap"
)

type ProjectService interface {
	CreateProject(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error)
	GetProjectByID(ctx context.Context, id int) (*dto.ProjectResponse, error)
	GetProjectsByUserID(ctx context.Context, userID int) ([]dto.ProjectResponse, error)
	GetAllProjects(ctx context.Context) ([]dto.ProjectResponse, error)
	UpdateProject(ctx context.Context, id int, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error)
	DeleteProject(ctx context.Context, id int) error
}

type projectService struct {
	repo     repository.ProjectRepository
	userRepo repository.UserRepository
}

func NewProjectService(repo repository.ProjectRepository, userRepo repository.UserRepository) ProjectService {
	return &projectService{repo: repo, userRepo: userRepo}
}

func (s *projectService) CreateProject(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	// Validasi input
	if err := util.ValidateRequired(req.Title, "Title"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateRequired(req.Description, "Description"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateRequired(req.TechStack, "Tech Stack"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.ProjectURL, "Project URL"); err != nil {
		logger.Log.Error("project url validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.GithubURL, "Github URL"); err != nil {
		logger.Log.Error("github url validation error", zap.Error(err))
		return nil, err
	}

	// Check user exists
	_, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		logger.Log.Error("user not found", zap.Int("user_id", req.UserID), zap.Error(err))
		return nil, fmt.Errorf("user tidak ditemukan")
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		logger.Log.Error("invalid start date format", zap.Error(err))
		return nil, fmt.Errorf("format tanggal mulai tidak valid (gunakan YYYY-MM-DD)")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		logger.Log.Error("invalid end date format", zap.Error(err))
		return nil, fmt.Errorf("format tanggal selesai tidak valid (gunakan YYYY-MM-DD)")
	}

	// Validasi logic: end date harus setelah start date
	if endDate.Before(startDate) {
		err := fmt.Errorf("tanggal selesai harus setelah tanggal mulai")
		logger.Log.Error("invalid date range", zap.Error(err))
		return nil, err
	}

	// Create project model
	project := &model.Project{
		UserID:      req.UserID,
		Title:       req.Title,
		Description: req.Description,
		TechStack:   req.TechStack,
		ProjectURL:  req.ProjectURL,
		GithubURL:   req.GithubURL,
		ImageURL:    req.ImageURL,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	// Save to database
	if err := s.repo.Create(ctx, project); err != nil {
		logger.Log.Error("failed to create project", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("project created successfully", zap.Int("project_id", project.ID))

	// Map to response
	response := &dto.ProjectResponse{
		ID:          project.ID,
		UserID:      project.UserID,
		Title:       project.Title,
		Description: project.Description,
		TechStack:   project.TechStack,
		ProjectURL:  project.ProjectURL,
		GithubURL:   project.GithubURL,
		ImageURL:    project.ImageURL,
		StartDate:   project.StartDate.Format("2006-01-02"),
		EndDate:     project.EndDate.Format("2006-01-02"),
	}

	return response, nil
}

func (s *projectService) GetProjectByID(ctx context.Context, id int) (*dto.ProjectResponse, error) {
	if id <= 0 {
		err := fmt.Errorf("invalid project ID")
		logger.Log.Error("invalid project id", zap.Int("id", id))
		return nil, err
	}

	project, err := s.repo.FindByID(ctx, id)
	if err != nil {
		logger.Log.Error("project not found", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	response := &dto.ProjectResponse{
		ID:          project.ID,
		UserID:      project.UserID,
		Title:       project.Title,
		Description: project.Description,
		TechStack:   project.TechStack,
		ProjectURL:  project.ProjectURL,
		GithubURL:   project.GithubURL,
		ImageURL:    project.ImageURL,
		StartDate:   project.StartDate.Format("2006-01-02"),
		EndDate:     project.EndDate.Format("2006-01-02"),
	}

	return response, nil
}

func (s *projectService) GetProjectsByUserID(ctx context.Context, userID int) ([]dto.ProjectResponse, error) {
	if userID <= 0 {
		err := fmt.Errorf("invalid user ID")
		logger.Log.Error("invalid user id", zap.Int("user_id", userID))
		return nil, err
	}

	projects, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		logger.Log.Error("failed to get projects by user id", zap.Int("user_id", userID), zap.Error(err))
		return nil, err
	}

	responses := make([]dto.ProjectResponse, 0, len(projects))
	for _, project := range projects {
		responses = append(responses, dto.ProjectResponse{
			ID:          project.ID,
			UserID:      project.UserID,
			Title:       project.Title,
			Description: project.Description,
			TechStack:   project.TechStack,
			ProjectURL:  project.ProjectURL,
			GithubURL:   project.GithubURL,
			ImageURL:    project.ImageURL,
			StartDate:   project.StartDate.Format("2006-01-02"),
			EndDate:     project.EndDate.Format("2006-01-02"),
		})
	}

	return responses, nil
}

func (s *projectService) GetAllProjects(ctx context.Context) ([]dto.ProjectResponse, error) {
	projects, err := s.repo.FindAll(ctx)
	if err != nil {
		logger.Log.Error("failed to get all projects", zap.Error(err))
		return nil, err
	}

	responses := make([]dto.ProjectResponse, 0, len(projects))
	for _, project := range projects {
		responses = append(responses, dto.ProjectResponse{
			ID:          project.ID,
			UserID:      project.UserID,
			Title:       project.Title,
			Description: project.Description,
			TechStack:   project.TechStack,
			ProjectURL:  project.ProjectURL,
			GithubURL:   project.GithubURL,
			ImageURL:    project.ImageURL,
			StartDate:   project.StartDate.Format("2006-01-02"),
			EndDate:     project.EndDate.Format("2006-01-02"),
		})
	}

	return responses, nil
}

func (s *projectService) UpdateProject(ctx context.Context, id int, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	if id <= 0 {
		err := fmt.Errorf("invalid project ID")
		logger.Log.Error("invalid project id", zap.Int("id", id))
		return nil, err
	}

	// Validasi input
	if err := util.ValidateRequired(req.Title, "Title"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateRequired(req.Description, "Description"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.ProjectURL, "Project URL"); err != nil {
		logger.Log.Error("project url validation error", zap.Error(err))
		return nil, err
	}

	// Check project exists
	project, err := s.repo.FindByID(ctx, id)
	if err != nil {
		logger.Log.Error("project not found", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		logger.Log.Error("invalid start date format", zap.Error(err))
		return nil, fmt.Errorf("format tanggal mulai tidak valid")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		logger.Log.Error("invalid end date format", zap.Error(err))
		return nil, fmt.Errorf("format tanggal selesai tidak valid")
	}

	// Update fields
	project.Title = req.Title
	project.Description = req.Description
	project.TechStack = req.TechStack
	project.ProjectURL = req.ProjectURL
	project.GithubURL = req.GithubURL
	project.ImageURL = req.ImageURL
	project.StartDate = startDate
	project.EndDate = endDate

	// Save changes
	if err := s.repo.Update(ctx, project); err != nil {
		logger.Log.Error("failed to update project", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	logger.Log.Info("project updated successfully", zap.Int("project_id", project.ID))

	response := &dto.ProjectResponse{
		ID:          project.ID,
		UserID:      project.UserID,
		Title:       project.Title,
		Description: project.Description,
		TechStack:   project.TechStack,
		ProjectURL:  project.ProjectURL,
		GithubURL:   project.GithubURL,
		ImageURL:    project.ImageURL,
		StartDate:   project.StartDate.Format("2006-01-02"),
		EndDate:     project.EndDate.Format("2006-01-02"),
	}

	return response, nil
}

func (s *projectService) DeleteProject(ctx context.Context, id int) error {
	if id <= 0 {
		err := fmt.Errorf("invalid project ID")
		logger.Log.Error("invalid project id", zap.Int("id", id))
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Log.Error("failed to delete project", zap.Int("id", id), zap.Error(err))
		return err
	}

	logger.Log.Info("project deleted successfully", zap.Int("project_id", id))
	return nil
}