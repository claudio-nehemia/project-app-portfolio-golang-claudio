package service_test

import (
	"context"
	"errors"
	"testing"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/internal/model"
	"project-app-portfolio-golang-claudio/internal/service"
)

// Mock Project Repository
type mockProjectRepository struct {
	projects map[int]*model.Project
	nextID   int
}

func newMockProjectRepository() *mockProjectRepository {
	return &mockProjectRepository{
		projects: make(map[int]*model.Project),
		nextID:   1,
	}
}

func (m *mockProjectRepository) Create(ctx context.Context, project *model.Project) error {
	project.ID = m.nextID
	m.nextID++
	m.projects[project.ID] = project
	return nil
}

func (m *mockProjectRepository) FindByID(ctx context.Context, id int) (*model.Project, error) {
	project, exists := m.projects[id]
	if !exists {
		return nil, errors.New("project not found")
	}
	return project, nil
}

func (m *mockProjectRepository) FindByUserID(ctx context.Context, userID int) ([]model.Project, error) {
	projects := []model.Project{}
	for _, project := range m.projects {
		if project.UserID == userID {
			projects = append(projects, *project)
		}
	}
	return projects, nil
}

func (m *mockProjectRepository) FindAll(ctx context.Context) ([]model.Project, error) {
	projects := []model.Project{}
	for _, project := range m.projects {
		projects = append(projects, *project)
	}
	return projects, nil
}

func (m *mockProjectRepository) Update(ctx context.Context, project *model.Project) error {
	if _, exists := m.projects[project.ID]; !exists {
		return errors.New("project not found")
	}
	m.projects[project.ID] = project
	return nil
}

func (m *mockProjectRepository) Delete(ctx context.Context, id int) error {
	if _, exists := m.projects[id]; !exists {
		return errors.New("project not found")
	}
	delete(m.projects, id)
	return nil
}

// Tests
func TestCreateProject_Success(t *testing.T) {
	userRepo := newMockUserRepository()
	projectRepo := newMockProjectRepository()
	
	// Create user first
	user := &model.User{Name: "John", Email: "john@example.com"}
	userRepo.Create(context.Background(), user)
	
	svc := service.NewProjectService(projectRepo, userRepo)
	
	req := dto.CreateProjectRequest{
		UserID:      user.ID,
		Title:       "Test Project",
		Description: "Test Description",
		TechStack:   "Go, PostgreSQL",
		StartDate:   "2024-01-01",
		EndDate:     "2024-12-31",
	}
	
	result, err := svc.CreateProject(context.Background(), req)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.Title != req.Title {
		t.Errorf("Expected title %s, got %s", req.Title, result.Title)
	}
}

func TestCreateProject_UserNotFound(t *testing.T) {
	userRepo := newMockUserRepository()
	projectRepo := newMockProjectRepository()
	svc := service.NewProjectService(projectRepo, userRepo)
	
	req := dto.CreateProjectRequest{
		UserID:      999,
		Title:       "Test Project",
		Description: "Test Description",
		TechStack:   "Go, PostgreSQL",
		StartDate:   "2024-01-01",
		EndDate:     "2024-12-31",
	}
	
	_, err := svc.CreateProject(context.Background(), req)
	
	if err == nil {
		t.Fatal("Expected error for non-existent user, got nil")
	}
}

func TestCreateProject_InvalidDateRange(t *testing.T) {
	userRepo := newMockUserRepository()
	projectRepo := newMockProjectRepository()
	
	user := &model.User{Name: "John", Email: "john@example.com"}
	userRepo.Create(context.Background(), user)
	
	svc := service.NewProjectService(projectRepo, userRepo)
	
	req := dto.CreateProjectRequest{
		UserID:      user.ID,
		Title:       "Test Project",
		Description: "Test Description",
		TechStack:   "Go, PostgreSQL",
		StartDate:   "2024-12-31",
		EndDate:     "2024-01-01",
	}
	
	_, err := svc.CreateProject(context.Background(), req)
	
	if err == nil {
		t.Fatal("Expected error for invalid date range, got nil")
	}
}

func TestGetProjectsByUserID_Success(t *testing.T) {
	userRepo := newMockUserRepository()
	projectRepo := newMockProjectRepository()
	
	user := &model.User{Name: "John", Email: "john@example.com"}
	userRepo.Create(context.Background(), user)
	
	svc := service.NewProjectService(projectRepo, userRepo)
	
	// Create projects
	for i := 0; i < 3; i++ {
		req := dto.CreateProjectRequest{
			UserID:      user.ID,
			Title:       "Project " + string(rune(i+'1')),
			Description: "Description",
			TechStack:   "Go",
			StartDate:   "2024-01-01",
			EndDate:     "2024-12-31",
		}
		svc.CreateProject(context.Background(), req)
	}
	
	// Get all projects
	results, err := svc.GetProjectsByUserID(context.Background(), user.ID)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if len(results) != 3 {
		t.Errorf("Expected 3 projects, got %d", len(results))
	}
}

func TestDeleteProject_Success(t *testing.T) {
	userRepo := newMockUserRepository()
	projectRepo := newMockProjectRepository()
	
	user := &model.User{Name: "John", Email: "john@example.com"}
	userRepo.Create(context.Background(), user)
	
	svc := service.NewProjectService(projectRepo, userRepo)
	
	req := dto.CreateProjectRequest{
		UserID:      user.ID,
		Title:       "Test Project",
		Description: "Test Description",
		TechStack:   "Go, PostgreSQL",
		StartDate:   "2024-01-01",
		EndDate:     "2024-12-31",
	}
	
	created, _ := svc.CreateProject(context.Background(), req)
	
	// Delete project
	err := svc.DeleteProject(context.Background(), created.ID)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Verify deletion
	_, err = svc.GetProjectByID(context.Background(), created.ID)
	if err == nil {
		t.Fatal("Expected error after deletion, got nil")
	}
}