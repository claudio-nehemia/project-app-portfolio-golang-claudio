package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"project-app-portfolio-golang-claudio/internal/dto"
	"project-app-portfolio-golang-claudio/internal/service"
	"project-app-portfolio-golang-claudio/internal/util"
	"project-app-portfolio-golang-claudio/pkg/logger"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("failed to decode request body", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.SendCreated(w, "User created successfully", result)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid user id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	result, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		logger.Log.Error("failed to get user", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusNotFound, err.Error())
		return
	}

	util.SendSuccess(w, "User retrieved successfully", result)
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetAllUsers(r.Context())
	if err != nil {
		logger.Log.Error("failed to get all users", zap.Error(err))
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendSuccess(w, "Users retrieved successfully", result)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid user id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("failed to decode request body", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.service.UpdateUser(r.Context(), id, req)
	if err != nil {
		logger.Log.Error("failed to update user", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.SendSuccess(w, "User updated successfully", result)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid user id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.service.DeleteUser(r.Context(), id); err != nil {
		logger.Log.Error("failed to delete user", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusNotFound, err.Error())
		return
	}

	util.SendSuccess(w, "User deleted successfully", nil)
}
