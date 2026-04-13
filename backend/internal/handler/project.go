package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/models"
	"github.com/taskflow/backend/internal/repository"
)

type ProjectHandler struct {
	projectRepo *repository.ProjectRepo
	taskRepo    *repository.TaskRepo
}

func NewProjectHandler(projectRepo *repository.ProjectRepo, taskRepo *repository.TaskRepo) *ProjectHandler {
	return &ProjectHandler{projectRepo: projectRepo, taskRepo: taskRepo}
}

type CreateProjectRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r.Context())
	projects, err := h.projectRepo.ListForUser(userID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to list projects")
		return
	}
	if projects == nil {
		projects = []models.Project{}
	}
	JSON(w, http.StatusOK, projects)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		ValidationError(w, map[string]string{"name": "is required"})
		return
	}

	userID := GetUserID(r.Context())
	project, err := h.projectRepo.Create(req.Name, req.Description, userID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to create project")
		return
	}

	JSON(w, http.StatusCreated, project)
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	project, err := h.projectRepo.GetByID(id)
	if err == sql.ErrNoRows {
		Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to get project")
		return
	}

	tasks, _ := h.taskRepo.ListByProject(id, nil, nil)
	project.Tasks = tasks

	JSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	userID := GetUserID(r.Context())
	if !h.projectRepo.IsOwner(id, userID) {
		Error(w, http.StatusForbidden, "only project owner can update")
		return
	}

	var req UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	project, err := h.projectRepo.Update(id, req.Name, req.Description)
	if err == sql.ErrNoRows {
		Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to update project")
		return
	}

	JSON(w, http.StatusOK, project)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	userID := GetUserID(r.Context())
	if !h.projectRepo.IsOwner(id, userID) {
		Error(w, http.StatusForbidden, "only project owner can delete")
		return
	}

	if err := h.projectRepo.Delete(id); err != nil {
		Error(w, http.StatusInternalServerError, "failed to delete project")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
