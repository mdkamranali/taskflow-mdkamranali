package database

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func Connect(dbURL string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dbURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		slog.Info("waiting for database", "attempt", i+1)
		time.Sleep(time.Second)
	}

	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

// RunMigrations applies pending database migrations from the specified path
func RunMigrations(db *sql.DB, migrationsPath string) error {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithDatabaseInstance("file://"+migrationsPath, "postgres", driver)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	slog.Info("migrations completed")
	return nil
}

func RunSeed(db *sql.DB) error {
	var exists bool
	db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE email = 'test@example.com')`).Scan(&exists)
	if exists {
		slog.Info("seed data already exists")
		return nil
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), 12)

	_, err := db.Exec(`
		INSERT INTO users (id, name, email, password) VALUES 
		('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Test User', 'test@example.com', $1)`,
		string(hash))
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO projects (id, name, description, owner_id) VALUES 
		('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'Demo Project', 'A sample project for testing', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11')`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date) VALUES 
		('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'Setup development environment', 'Install all required dependencies', 'done', 'high', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2024-12-01'),
		('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44', 'Implement user authentication', 'Add JWT-based auth', 'in_progress', 'high', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2024-12-15'),
		('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a55', 'Write API documentation', 'Document all endpoints', 'todo', 'medium', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', NULL, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2024-12-20')`)
	if err != nil {
		return err
	}

	slog.Info("seed data created")
	return nil
}
