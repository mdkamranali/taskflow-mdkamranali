package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/taskflow/backend/internal/models"
)

type ProjectRepo struct {
	db *sql.DB
}

func NewProjectRepo(db *sql.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Create(name string, description *string, ownerID uuid.UUID) (*models.Project, error) {
	project := &models.Project{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		OwnerID:     ownerID,
	}

	err := r.db.QueryRow(`
		INSERT INTO projects (id, name, description, owner_id)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at`,
		project.ID, name, description, ownerID,
	).Scan(&project.CreatedAt)

	if err != nil {
		return nil, err
	}
	return project, nil
}

func (r *ProjectRepo) GetByID(id uuid.UUID) (*models.Project, error) {
	project := &models.Project{}
	err := r.db.QueryRow(`
		SELECT id, name, description, owner_id, created_at
		FROM projects WHERE id = $1`,
		id,
	).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)

	if err != nil {
		return nil, err
	}
	return project, nil
}

func (r *ProjectRepo) ListForUser(userID uuid.UUID) ([]models.Project, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *ProjectRepo) Update(id uuid.UUID, name *string, description *string) (*models.Project, error) {
	project := &models.Project{}
	err := r.db.QueryRow(`
		UPDATE projects
		SET name = COALESCE($2, name), description = COALESCE($3, description)
		WHERE id = $1
		RETURNING id, name, description, owner_id, created_at`,
		id, name, description,
	).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.CreatedAt)

	if err != nil {
		return nil, err
	}
	return project, nil
}

func (r *ProjectRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM projects WHERE id = $1`, id)
	return err
}

func (r *ProjectRepo) IsOwner(projectID, userID uuid.UUID) bool {
	var isOwner bool
	r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND owner_id = $2)`,
		projectID, userID).Scan(&isOwner)
	return isOwner
}
