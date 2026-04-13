package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/models"
	"github.com/taskflow/backend/internal/repository"
)

type TaskHandler struct {
	taskRepo    *repository.TaskRepo
	projectRepo *repository.ProjectRepo
}

func NewTaskHandler(taskRepo *repository.TaskRepo, projectRepo *repository.ProjectRepo) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo, projectRepo: projectRepo}
}

type CreateTaskRequest struct {
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	DueDate     *string    `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	Priority    *string    `json:"priority"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	DueDate     *string    `json:"due_date"`
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	var status *string
	var assigneeID *uuid.UUID

	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
	}
	if a := r.URL.Query().Get("assignee"); a != "" {
		if id, err := uuid.Parse(a); err == nil {
			assigneeID = &id
		}
	}

	tasks, err := h.taskRepo.ListByProject(projectID, status, assigneeID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to list tasks")
		return
	}
	if tasks == nil {
		tasks = []models.Task{}
	}

	JSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid project id")
		return
	}

	_, err = h.projectRepo.GetByID(projectID)
	if err == sql.ErrNoRows {
		Error(w, http.StatusNotFound, "not found")
		return
	}

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		ValidationError(w, map[string]string{"title": "is required"})
		return
	}

	status := models.StatusTodo
	if req.Status != "" {
		status = models.TaskStatus(req.Status)
	}
	priority := models.PriorityMedium
	if req.Priority != "" {
		priority = models.TaskPriority(req.Priority)
	}

	userID := GetUserID(r.Context())
	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		ProjectID:   projectID,
		AssigneeID:  req.AssigneeID,
		CreatorID:   userID,
	}

	if req.DueDate != nil {
		t, _ := parseDate(*req.DueDate)
		task.DueDate = t
	}

	task, err = h.taskRepo.Create(task)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to create task")
		return
	}

	JSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid task id")
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	update := repository.TaskUpdate{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		AssigneeID:  req.AssigneeID,
		DueDate:     req.DueDate,
	}

	task, err := h.taskRepo.Update(taskID, update)
	if err == sql.ErrNoRows {
		Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to update task")
		return
	}

	JSON(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.taskRepo.GetByID(taskID)
	if err == sql.ErrNoRows {
		Error(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to get task")
		return
	}

	userID := GetUserID(r.Context())
	isOwner := h.projectRepo.IsOwner(task.ProjectID, userID)
	isCreator := task.CreatorID == userID

	if !isOwner && !isCreator {
		Error(w, http.StatusForbidden, "only project owner or task creator can delete")
		return
	}

	if err := h.taskRepo.Delete(taskID); err != nil {
		Error(w, http.StatusInternalServerError, "failed to delete task")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseDate(s string) (*time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
