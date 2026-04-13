package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/models"
)

type TaskRepo struct {
	db *sql.DB
}

func NewTaskRepo(db *sql.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) Create(task *models.Task) (*models.Task, error) {
	task.ID = uuid.New()
	err := r.db.QueryRow(`
		INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at`,
		task.ID, task.Title, task.Description, task.Status, task.Priority,
		task.ProjectID, task.AssigneeID, task.CreatorID, task.DueDate,
	).Scan(&task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepo) GetByID(id uuid.UUID) (*models.Task, error) {
	task := &models.Task{}
	err := r.db.QueryRow(`
		SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		FROM tasks WHERE id = $1`,
		id,
	).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepo) ListByProject(projectID uuid.UUID, status *string, assigneeID *uuid.UUID) ([]models.Task, error) {
	query := `SELECT id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1`
	args := []interface{}{projectID}
	argNum := 2

	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", argNum)
		args = append(args, *status)
		argNum++
	}
	if assigneeID != nil {
		query += fmt.Sprintf(" AND assignee_id = $%d", argNum)
		args = append(args, *assigneeID)
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.ProjectID, &t.AssigneeID, &t.CreatorID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

type TaskUpdate struct {
	Title       *string
	Description *string
	Status      *string
	Priority    *string
	AssigneeID  *uuid.UUID
	DueDate     *string
}

func (r *TaskRepo) Update(id uuid.UUID, update TaskUpdate) (*models.Task, error) {
	var sets []string
	var args []interface{}
	argNum := 1

	if update.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", argNum))
		args = append(args, *update.Title)
		argNum++
	}
	if update.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argNum))
		args = append(args, *update.Description)
		argNum++
	}
	if update.Status != nil {
		sets = append(sets, fmt.Sprintf("status = $%d", argNum))
		args = append(args, *update.Status)
		argNum++
	}
	if update.Priority != nil {
		sets = append(sets, fmt.Sprintf("priority = $%d", argNum))
		args = append(args, *update.Priority)
		argNum++
	}
	if update.AssigneeID != nil {
		sets = append(sets, fmt.Sprintf("assignee_id = $%d", argNum))
		args = append(args, *update.AssigneeID)
		argNum++
	}
	if update.DueDate != nil {
		sets = append(sets, fmt.Sprintf("due_date = $%d", argNum))
		args = append(args, *update.DueDate)
		argNum++
	}

	if len(sets) == 0 {
		return r.GetByID(id)
	}

	sets = append(sets, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := fmt.Sprintf(`UPDATE tasks SET %s WHERE id = $%d
		RETURNING id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at`,
		strings.Join(sets, ", "), argNum)

	task := &models.Task{}
	err := r.db.QueryRow(query, args...).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority,
		&task.ProjectID, &task.AssigneeID, &task.CreatorID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	return err
}
