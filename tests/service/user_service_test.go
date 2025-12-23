package service_test

import (
	"context"
	"errors"
	"testing"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/internal/model"
	"project-app-portfolio-golang-claudio/internal/service"
)

// Mock User Repository
type mockUserRepository struct {
	users map[int]*model.User
	nextID int
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[int]*model.User),
		nextID: 1,
	}
}

func (m *mockUserRepository) Create(ctx context.Context, user *model.User) error {
	user.ID = m.nextID
	m.nextID++
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) FindByID(ctx context.Context, id int) (*model.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *mockUserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	users := []model.User{}
	for _, user := range m.users {
		users = append(users, *user)
	}
	return users, nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *model.User) error {
	if _, exists := m.users[user.ID]; !exists {
		return errors.New("user not found")
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id int) error {
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

// Tests
func TestCreateUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	req := dto.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		Bio:   "Software Developer",
	}
	
	result, err := svc.CreateUser(context.Background(), req)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.Name != req.Name {
		t.Errorf("Expected name %s, got %s", req.Name, result.Name)
	}
	
	if result.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, result.Email)
	}
}

func TestCreateUser_InvalidEmail(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	req := dto.CreateUserRequest{
		Name:  "John Doe",
		Email: "invalid-email",
		Bio:   "Software Developer",
	}
	
	_, err := svc.CreateUser(context.Background(), req)
	
	if err == nil {
		t.Fatal("Expected error for invalid email, got nil")
	}
}

func TestCreateUser_EmptyName(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	req := dto.CreateUserRequest{
		Name:  "",
		Email: "john@example.com",
		Bio:   "Software Developer",
	}
	
	_, err := svc.CreateUser(context.Background(), req)
	
	if err == nil {
		t.Fatal("Expected error for empty name, got nil")
	}
}

func TestGetUserByID_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	// Create user first
	createReq := dto.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		Bio:   "Software Developer",
	}
	
	created, _ := svc.CreateUser(context.Background(), createReq)
	
	// Get user
	result, err := svc.GetUserByID(context.Background(), created.ID)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, result.ID)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	_, err := svc.GetUserByID(context.Background(), 999)
	
	if err == nil {
		t.Fatal("Expected error for non-existent user, got nil")
	}
}

func TestUpdateUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	// Create user first
	createReq := dto.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		Bio:   "Software Developer",
	}
	
	created, _ := svc.CreateUser(context.Background(), createReq)
	
	// Update user
	updateReq := dto.UpdateUserRequest{
		Name: "John Smith",
		Bio:  "Senior Developer",
	}
	
	result, err := svc.UpdateUser(context.Background(), created.ID, updateReq)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.Name != updateReq.Name {
		t.Errorf("Expected name %s, got %s", updateReq.Name, result.Name)
	}
}

func TestDeleteUser_Success(t *testing.T) {
	repo := newMockUserRepository()
	svc := service.NewUserService(repo)
	
	// Create user first
	createReq := dto.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
		Bio:   "Software Developer",
	}
	
	created, _ := svc.CreateUser(context.Background(), createReq)
	
	// Delete user
	err := svc.DeleteUser(context.Background(), created.ID)
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Verify deletion
	_, err = svc.GetUserByID(context.Background(), created.ID)
	if err == nil {
		t.Fatal("Expected error after deletion, got nil")
	}
}
