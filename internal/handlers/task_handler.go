// Package handlers contiene la capa de transporte HTTP.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"api-go-tareas/internal/models"
	"api-go-tareas/internal/repository"
)

// TaskStore es lo que los handlers necesitan del repositorio.
// Al ser una interfaz, los handlers se prueban sin base de datos.
type TaskStore interface {
	Create(ctx context.Context, in models.CreateTaskInput) (*models.Task, error)
	GetByID(ctx context.Context, id int64) (*models.Task, error)
	FetchAll(ctx context.Context) ([]models.Task, error)
	Ping(ctx context.Context) error
}

// TaskHandler expone las tareas por HTTP.
type TaskHandler struct {
	store TaskStore
}

// NewTaskHandler crea el handler sobre un almacenamiento.
func NewTaskHandler(store TaskStore) *TaskHandler {
	return &TaskHandler{store: store}
}

// Routes registra las rutas de la API.
func (h *TaskHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /tasks", h.Create)
	mux.HandleFunc("GET /tasks", h.List)
	mux.HandleFunc("GET /tasks/{id}", h.Get)
	return mux
}

// Health responde 200 si la base de datos está disponible y 503 si no.
func (h *TaskHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Ping(r.Context()); err != nil {
		log.Printf("health: la base de datos no responde: %v", err)
		writeError(w, http.StatusServiceUnavailable, "base de datos no disponible")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Create guarda una tarea nueva (POST /tasks).
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var in models.CreateTaskInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, "el campo title es obligatorio")
		return
	}

	task, err := h.store.Create(r.Context(), in)
	if err != nil {
		log.Printf("crear tarea: %v", err)
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// List devuelve todas las tareas (GET /tasks).
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.FetchAll(r.Context())
	if err != nil {
		log.Printf("listar tareas: %v", err)
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

// Get devuelve una tarea por id (GET /tasks/{id}).
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id inválido")
		return
	}

	task, err := h.store.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "tarea no encontrada")
		return
	}
	if err != nil {
		log.Printf("buscar tarea %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("escribir respuesta: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
