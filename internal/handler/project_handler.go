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

type ProjectHandler struct {
	service service.ProjectService
}

func NewProjectHandler(service service.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProjectRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("failed to decode request body", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.service.CreateProject(r.Context(), req)
	if err != nil {
		logger.Log.Error("failed to create project", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.SendCreated(w, "Project created successfully", result)
}

func (h *ProjectHandler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid project id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}

	result, err := h.service.GetProjectByID(r.Context(), id)
	if err != nil {
		logger.Log.Error("failed to get project", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusNotFound, err.Error())
		return
	}

	util.SendSuccess(w, "Project retrieved successfully", result)
}

func (h *ProjectHandler) GetProjectsByUserID(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		logger.Log.Error("invalid user id", zap.String("user_id", userIDStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	result, err := h.service.GetProjectsByUserID(r.Context(), userID)
	if err != nil {
		logger.Log.Error("failed to get projects by user id", zap.Int("user_id", userID), zap.Error(err))
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendSuccess(w, "Projects retrieved successfully", result)
}

func (h *ProjectHandler) GetAllProjects(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetAllProjects(r.Context())
	if err != nil {
		logger.Log.Error("failed to get all projects", zap.Error(err))
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendSuccess(w, "Projects retrieved successfully", result)
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid project id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}

	var req dto.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Log.Error("failed to decode request body", zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	result, err := h.service.UpdateProject(r.Context(), id, req)
	if err != nil {
		logger.Log.Error("failed to update project", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.SendSuccess(w, "Project updated successfully", result)
}

func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Log.Error("invalid project id", zap.String("id", idStr), zap.Error(err))
		util.SendError(w, http.StatusBadRequest, "Invalid project ID")
		return
	}

	if err := h.service.DeleteProject(r.Context(), id); err != nil {
		logger.Log.Error("failed to delete project", zap.Int("id", id), zap.Error(err))
		util.SendError(w, http.StatusNotFound, err.Error())
		return
	}

	util.SendSuccess(w, "Project deleted successfully", nil)
}