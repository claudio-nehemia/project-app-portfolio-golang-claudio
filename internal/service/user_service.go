package service

import (
	"context"
	"fmt"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/internal/model"
	"project-app-portfolio-golang-claudio/internal/repository"
	"project-app-portfolio-golang-claudio/internal/util"
	"project-app-portfolio-golang-claudio/pkg/logger"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUserByID(ctx context.Context, id int) (*dto.UserResponse, error)
	GetAllUsers(ctx context.Context) ([]dto.UserResponse, error)
	UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id int) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Validasi input
	if err := util.ValidateRequired(req.Name, "Name"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateEmail(req.Email); err != nil {
		logger.Log.Error("email validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.GithubURL, "Github URL"); err != nil {
		logger.Log.Error("github url validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.LinkedinURL, "LinkedIn URL"); err != nil {
		logger.Log.Error("linkedin url validation error", zap.Error(err))
		return nil, err
	}

	// Check email sudah digunakan atau belum
	existingUser, _ := s.repo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		err := fmt.Errorf("email sudah terdaftar")
		logger.Log.Error("email already exists", zap.String("email", req.Email))
		return nil, err
	}

	// Create user model
	user := &model.User{
		Name:        req.Name,
		Email:       req.Email,
		Bio:         req.Bio,
		AvatarURL:   req.AvatarURL,
		GithubURL:   req.GithubURL,
		LinkedinURL: req.LinkedinURL,
	}

	// Save to database
	if err := s.repo.Create(ctx, user); err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("user created successfully", zap.Int("user_id", user.ID))

	// Map to response
	response := &dto.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Bio:         user.Bio,
		AvatarURL:   user.AvatarURL,
		GithubURL:   user.GithubURL,
		LinkedinURL: user.LinkedinURL,
	}

	return response, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	if id <= 0 {
		err := fmt.Errorf("invalid user ID")
		logger.Log.Error("invalid user id", zap.Int("id", id))
		return nil, err
	}

	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		logger.Log.Error("user not found", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	response := &dto.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Bio:         user.Bio,
		AvatarURL:   user.AvatarURL,
		GithubURL:   user.GithubURL,
		LinkedinURL: user.LinkedinURL,
	}

	return response, nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]dto.UserResponse, error) {
	users, err := s.repo.FindAll(ctx)
	if err != nil {
		logger.Log.Error("failed to get all users", zap.Error(err))
		return nil, err
	}

	responses := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, dto.UserResponse{
			ID:          user.ID,
			Name:        user.Name,
			Email:       user.Email,
			Bio:         user.Bio,
			AvatarURL:   user.AvatarURL,
			GithubURL:   user.GithubURL,
			LinkedinURL: user.LinkedinURL,
		})
	}

	return responses, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	if id <= 0 {
		err := fmt.Errorf("invalid user ID")
		logger.Log.Error("invalid user id", zap.Int("id", id))
		return nil, err
	}

	// Validasi input
	if err := util.ValidateRequired(req.Name, "Name"); err != nil {
		logger.Log.Error("validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.GithubURL, "Github URL"); err != nil {
		logger.Log.Error("github url validation error", zap.Error(err))
		return nil, err
	}

	if err := util.ValidateURL(req.LinkedinURL, "LinkedIn URL"); err != nil {
		logger.Log.Error("linkedin url validation error", zap.Error(err))
		return nil, err
	}

	// Check user exists
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		logger.Log.Error("user not found", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	// Update fields
	user.Name = req.Name
	user.Bio = req.Bio
	user.AvatarURL = req.AvatarURL
	user.GithubURL = req.GithubURL
	user.LinkedinURL = req.LinkedinURL

	// Save changes
	if err := s.repo.Update(ctx, user); err != nil {
		logger.Log.Error("failed to update user", zap.Int("id", id), zap.Error(err))
		return nil, err
	}

	logger.Log.Info("user updated successfully", zap.Int("user_id", user.ID))

	response := &dto.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Bio:         user.Bio,
		AvatarURL:   user.AvatarURL,
		GithubURL:   user.GithubURL,
		LinkedinURL: user.LinkedinURL,
	}

	return response, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int) error {
	if id <= 0 {
		err := fmt.Errorf("invalid user ID")
		logger.Log.Error("invalid user id", zap.Int("id", id))
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Log.Error("failed to delete user", zap.Int("id", id), zap.Error(err))
		return err
	}

	logger.Log.Info("user deleted successfully", zap.Int("user_id", id))
	return nil
}
