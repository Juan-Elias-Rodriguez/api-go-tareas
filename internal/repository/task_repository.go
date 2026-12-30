// Package repository implementa el acceso a Postgres con pgxpool.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-go-tareas/internal/models"
)

// ErrNotFound indica que el registro pedido no existe.
var ErrNotFound = errors.New("tarea no encontrada")

// TaskRepository guarda y recupera tareas en Postgres.
type TaskRepository struct {
	pool *pgxpool.Pool
}

// NewTaskRepository crea un repositorio sobre un pool de conexiones.
func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

const schema = `
CREATE TABLE IF NOT EXISTS tasks (
	id          BIGSERIAL PRIMARY KEY,
	title       TEXT        NOT NULL,
	description TEXT        NOT NULL DEFAULT '',
	done        BOOLEAN     NOT NULL DEFAULT FALSE,
	created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
)`

// EnsureSchema crea la tabla si todavía no existe.
func (r *TaskRepository) EnsureSchema(ctx context.Context) error {
	if _, err := r.pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("crear tabla tasks: %w", err)
	}
	return nil
}

// Ping comprueba que la base de datos responde.
func (r *TaskRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

// Create inserta una tarea y devuelve el registro guardado.
func (r *TaskRepository) Create(ctx context.Context, in models.CreateTaskInput) (*models.Task, error) {
	const q = `
		INSERT INTO tasks (title, description)
		VALUES ($1, $2)
		RETURNING id, title, description, done, created_at`

	var t models.Task
	err := r.pool.QueryRow(ctx, q, in.Title, in.Description).
		Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insertar tarea: %w", err)
	}
	return &t, nil
}

// GetByID busca una tarea por su id. Devuelve ErrNotFound si no existe.
func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*models.Task, error) {
	const q = `
		SELECT id, title, description, done, created_at
		FROM tasks WHERE id = $1`

	var t models.Task
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("buscar tarea %d: %w", id, err)
	}
	return &t, nil
}

// FetchAll devuelve todas las tareas, de la más nueva a la más vieja.
func (r *TaskRepository) FetchAll(ctx context.Context) ([]models.Task, error) {
	const q = `
		SELECT id, title, description, done, created_at
		FROM tasks ORDER BY id DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("listar tareas: %w", err)
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("leer tarea: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer tareas: %w", err)
	}
	return tasks, nil
}
