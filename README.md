# TaskFlow

A minimal task management system with JWT authentication, projects, and tasks.

## Tech Stack

- Go 1.22 with Chi router
- PostgreSQL 15
- JWT authentication (bcrypt cost 12)
- golang-migrate for database migrations
- Docker multi-stage builds

## Architecture Decisions

**Project Structure**: Followed a clean layered architecture - handlers for HTTP concerns, repository for data access. No service layer since the business logic is straightforward. This keeps the codebase simple without unnecessary abstraction.

**Chi Router**: Lightweight, idiomatic Go router with good middleware support. No framework overhead.

**Repository Pattern**: Direct SQL queries instead of an ORM. More control, better performance, and explicit queries that are easy to debug.

**Migrations**: Using golang-migrate embedded in the application. Migrations run automatically on startup, making deployment simpler.

**Seed Data**: Generated at runtime with proper bcrypt hashing rather than storing hashed passwords in SQL files.

**What I Left Out**: 
- Pagination (would add for production)
- Rate limiting
- Request ID tracking
- Comprehensive input validation
- Unit tests (time constraint)

## Running Locally

```bash
git clone <repo-url>
cd taskflow
cp .env.example .env
# Edit .env and set a secure JWT_SECRET
docker compose up
```

API available at http://localhost:3000

## Running Migrations

Migrations run automatically when the container starts. No manual steps needed.

## Test Credentials

```
Email:    test@example.com
Password: password123
```

## API Reference

A Bruno collection is included in `api-collection/` for testing all endpoints. Open it with [Bruno](https://www.usebruno.com/).

### Authentication

**Register**
```
POST /auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "secret123"
}

Response: { "token": "eyJ..." }
```

**Login**
```
POST /auth/login
Content-Type: application/json

{
  "email": "test@example.com",
  "password": "password123"
}

Response: { "token": "eyJ..." }
```

### Projects (requires Authorization: Bearer <token>)

**List Projects**
```
GET /projects

Response: [{ "id": "...", "name": "...", "description": "...", "owner_id": "...", "created_at": "..." }]
```

**Create Project**
```
POST /projects
Content-Type: application/json

{
  "name": "My Project",
  "description": "Optional description"
}
```

**Get Project**
```
GET /projects/:id

Response: { ...project, "tasks": [...] }
```

**Update Project** (owner only)
```
PATCH /projects/:id
Content-Type: application/json

{
  "name": "Updated Name",
  "description": "Updated description"
}
```

**Delete Project** (owner only)
```
DELETE /projects/:id
```

### Tasks (requires Authorization: Bearer <token>)

**List Tasks**
```
GET /projects/:id/tasks
GET /projects/:id/tasks?status=todo
GET /projects/:id/tasks?assignee=<user-uuid>
```

**Create Task**
```
POST /projects/:id/tasks
Content-Type: application/json

{
  "title": "Task title",
  "description": "Optional",
  "status": "todo",
  "priority": "high",
  "assignee_id": "uuid or null",
  "due_date": "2024-12-31"
}
```

**Update Task**
```
PATCH /tasks/:id
Content-Type: application/json

{
  "title": "Updated",
  "status": "in_progress",
  "priority": "medium"
}
```

**Delete Task** (project owner or task creator only)
```
DELETE /tasks/:id
```

### Error Responses

```json
// Validation error (400)
{
  "error": "validation failed",
  "fields": { "email": "is required" }
}

// Unauthorized (401)
{ "error": "invalid token" }

// Forbidden (403)
{ "error": "only project owner can delete" }

// Not found (404)
{ "error": "not found" }
```

## What I'd Do With More Time

- Add comprehensive unit and integration tests
- Implement pagination for list endpoints
- Add rate limiting middleware
- Request tracing with correlation IDs
- More robust input validation (email format, enum values)
- Refresh token mechanism
- User profile endpoint
- Task comments/activity log
- WebSocket for real-time updates
