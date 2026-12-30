// Package models define las entidades de datos de la API.
package models

import "time"

// Task representa una tarea guardada en la tabla "tasks".
type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateTaskInput son los datos que el cliente envía para crear una tarea.
type CreateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
