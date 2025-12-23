package repository

import (
	"context"
	"fmt"
	"project-app-portfolio-golang-claudio/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository interface {
	Create(ctx context.Context, project *model.Project) error
	FindByID(ctx context.Context, id int) (*model.Project, error)
	FindByUserID(ctx context.Context, userID int) ([]model.Project, error)
	FindAll(ctx context.Context) ([]model.Project, error)
	Update(ctx context.Context, project *model.Project) error
	Delete(ctx context.Context, id int) error
}

type projectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, project *model.Project) error {
	query := `
		INSERT INTO projects (user_id, title, description, tech_stack, project_url, github_url, image_url, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		project.UserID, project.Title, project.Description, project.TechStack,
		project.ProjectURL, project.GithubURL, project.ImageURL, project.StartDate, project.EndDate,
	).Scan(&project.ID, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	return nil
}

func (r *projectRepository) FindByID(ctx context.Context, id int) (*model.Project, error) {
	query := `
		SELECT id, user_id, title, description, tech_stack, project_url, github_url, 
		       image_url, start_date, end_date, created_at, updated_at
		FROM projects WHERE id = $1
	`

	project := &model.Project{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&project.ID, &project.UserID, &project.Title, &project.Description,
		&project.TechStack, &project.ProjectURL, &project.GithubURL,
		&project.ImageURL, &project.StartDate, &project.EndDate,
		&project.CreatedAt, &project.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("project not found: %w", err)
	}

	return project, nil
}

func (r *projectRepository) FindByUserID(ctx context.Context, userID int) ([]model.Project, error) {
	query := `
		SELECT id, user_id, title, description, tech_stack, project_url, github_url, 
		       image_url, start_date, end_date, created_at, updated_at
		FROM projects WHERE user_id = $1 ORDER BY start_date DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch projects: %w", err)
	}
	defer rows.Close()

	projects := []model.Project{}
	for rows.Next() {
		var project model.Project
		err := rows.Scan(
			&project.ID, &project.UserID, &project.Title, &project.Description,
			&project.TechStack, &project.ProjectURL, &project.GithubURL,
			&project.ImageURL, &project.StartDate, &project.EndDate,
			&project.CreatedAt, &project.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}

	return projects, nil
}

func (r *projectRepository) FindAll(ctx context.Context) ([]model.Project, error) {
	query := `
		SELECT id, user_id, title, description, tech_stack, project_url, github_url, 
		       image_url, start_date, end_date, created_at, updated_at
		FROM projects ORDER BY start_date DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch projects: %w", err)
	}
	defer rows.Close()

	projects := []model.Project{}
	for rows.Next() {
		var project model.Project
		err := rows.Scan(
			&project.ID, &project.UserID, &project.Title, &project.Description,
			&project.TechStack, &project.ProjectURL, &project.GithubURL,
			&project.ImageURL, &project.StartDate, &project.EndDate,
			&project.CreatedAt, &project.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}

	return projects, nil
}

func (r *projectRepository) Update(ctx context.Context, project *model.Project) error {
	query := `
		UPDATE projects 
		SET title = $1, description = $2, tech_stack = $3, project_url = $4, 
		    github_url = $5, image_url = $6, start_date = $7, end_date = $8,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
		RETURNING updated_at
	`

	err := r.db.QueryRow(
		ctx, query,
		project.Title, project.Description, project.TechStack, project.ProjectURL,
		project.GithubURL, project.ImageURL, project.StartDate, project.EndDate, project.ID,
	).Scan(&project.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	return nil
}

func (r *projectRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM projects WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}