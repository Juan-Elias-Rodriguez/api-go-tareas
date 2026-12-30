package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api-go-tareas/internal/models"
	"api-go-tareas/internal/repository"
)

// fakeStore es un almacenamiento en memoria solo para probar los handlers.
type fakeStore struct {
	tasks   []models.Task
	err     error // si no es nil, todas las operaciones fallan con este error
	ctxSeen context.Context
}

func (f *fakeStore) Create(ctx context.Context, in models.CreateTaskInput) (*models.Task, error) {
	f.ctxSeen = ctx
	if f.err != nil {
		return nil, f.err
	}
	t := models.Task{ID: int64(len(f.tasks) + 1), Title: in.Title, Description: in.Description, CreatedAt: time.Now()}
	f.tasks = append(f.tasks, t)
	return &t, nil
}

func (f *fakeStore) GetByID(ctx context.Context, id int64) (*models.Task, error) {
	f.ctxSeen = ctx
	if f.err != nil {
		return nil, f.err
	}
	for _, t := range f.tasks {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeStore) FetchAll(ctx context.Context) ([]models.Task, error) {
	f.ctxSeen = ctx
	if f.err != nil {
		return nil, f.err
	}
	return f.tasks, nil
}

func (f *fakeStore) Ping(ctx context.Context) error { return f.err }

func hacer(t *testing.T, store *fakeStore, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	NewTaskHandler(store).Routes().ServeHTTP(rec, req)
	return rec
}

func TestCreate(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
		store  *fakeStore
		codigo int
	}{
		{"ok", `{"title":"Estudiar Go","description":"goroutines"}`, &fakeStore{}, http.StatusCreated},
		{"sin título", `{"title":"   "}`, &fakeStore{}, http.StatusBadRequest},
		{"json inválido", `{"title":`, &fakeStore{}, http.StatusBadRequest},
		{"campo desconocido", `{"title":"x","otro":1}`, &fakeStore{}, http.StatusBadRequest},
		{"falla la base", `{"title":"x"}`, &fakeStore{err: errors.New("db caída")}, http.StatusInternalServerError},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := hacer(t, c.store, http.MethodPost, "/tasks", c.cuerpo)
			if rec.Code != c.codigo {
				t.Fatalf("código = %d, se esperaba %d (%s)", rec.Code, c.codigo, rec.Body)
			}
		})
	}
}

func TestCreateDevuelveLaTareaGuardada(t *testing.T) {
	rec := hacer(t, &fakeStore{}, http.MethodPost, "/tasks", `{"title":"Estudiar Go"}`)
	var got models.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 1 || got.Title != "Estudiar Go" {
		t.Errorf("tarea devuelta incorrecta: %+v", got)
	}
}

func TestGet(t *testing.T) {
	store := &fakeStore{tasks: []models.Task{{ID: 1, Title: "una"}}}
	casos := []struct {
		nombre string
		ruta   string
		store  *fakeStore
		codigo int
	}{
		{"existe", "/tasks/1", store, http.StatusOK},
		{"no existe", "/tasks/99", store, http.StatusNotFound},
		{"id no numérico", "/tasks/abc", store, http.StatusBadRequest},
		{"id negativo", "/tasks/-3", store, http.StatusBadRequest},
		{"falla la base", "/tasks/1", &fakeStore{err: errors.New("db caída")}, http.StatusInternalServerError},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := hacer(t, c.store, http.MethodGet, c.ruta, "")
			if rec.Code != c.codigo {
				t.Fatalf("código = %d, se esperaba %d", rec.Code, c.codigo)
			}
		})
	}
}

func TestList(t *testing.T) {
	store := &fakeStore{tasks: []models.Task{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}}}
	rec := hacer(t, store, http.MethodGet, "/tasks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d", rec.Code)
	}
	var got []models.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != 2 {
		t.Errorf("lista incorrecta: %v (%v)", got, err)
	}
	if rec := hacer(t, &fakeStore{err: errors.New("x")}, http.MethodGet, "/tasks", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("con la base caída se esperaba 500, se obtuvo %d", rec.Code)
	}
}

func TestHealth(t *testing.T) {
	if rec := hacer(t, &fakeStore{}, http.MethodGet, "/health", ""); rec.Code != http.StatusOK {
		t.Errorf("health ok: código %d", rec.Code)
	}
	if rec := hacer(t, &fakeStore{err: errors.New("x")}, http.MethodGet, "/health", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("health caído: código %d", rec.Code)
	}
}

func TestMetodoNoPermitido(t *testing.T) {
	if rec := hacer(t, &fakeStore{}, http.MethodDelete, "/tasks", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("código = %d, se esperaba 405", rec.Code)
	}
}

// El contexto del request HTTP debe llegar hasta el repositorio.
func TestPropagaElContextDelRequest(t *testing.T) {
	store := &fakeStore{}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil).WithContext(ctx)
	NewTaskHandler(store).Routes().ServeHTTP(httptest.NewRecorder(), req)

	cancel()
	if store.ctxSeen == nil || store.ctxSeen.Err() == nil {
		t.Error("el repositorio no recibió el contexto del request (no se canceló con él)")
	}
}
