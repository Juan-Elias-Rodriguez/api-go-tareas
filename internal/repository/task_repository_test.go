package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"api-go-tareas/internal/models"
)

// Estas pruebas usan una base Postgres real. Se activan definiendo TEST_DB_URL
// (por ejemplo, una base local con docker). Sin esa variable se omiten.
func nuevoRepo(t *testing.T) *TaskRepository {
	t.Helper()
	url := os.Getenv("TEST_DB_URL")
	if url == "" {
		t.Skip("TEST_DB_URL no definida: se omiten las pruebas con base real")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)

	repo := NewTaskRepository(pool)
	if err := repo.EnsureSchema(ctx); err != nil {
		t.Fatalf("schema: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE tasks RESTART IDENTITY"); err != nil {
		t.Fatalf("limpiar: %v", err)
	}
	return repo
}

func TestCrearYRecuperar(t *testing.T) {
	repo := nuevoRepo(t)
	ctx := context.Background()

	creada, err := repo.Create(ctx, models.CreateTaskInput{Title: "Estudiar Go", Description: "pgx"})
	if err != nil {
		t.Fatal(err)
	}
	if creada.ID != 1 || creada.Done || creada.CreatedAt.IsZero() {
		t.Errorf("tarea creada incorrecta: %+v", creada)
	}

	leida, err := repo.GetByID(ctx, creada.ID)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Title != "Estudiar Go" || leida.Description != "pgx" {
		t.Errorf("tarea leída incorrecta: %+v", leida)
	}
}

func TestGetByIDNoExiste(t *testing.T) {
	repo := nuevoRepo(t)
	if _, err := repo.GetByID(context.Background(), 12345); !errors.Is(err, ErrNotFound) {
		t.Errorf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestFetchAllDevuelveLasMasNuevasPrimero(t *testing.T) {
	repo := nuevoRepo(t)
	ctx := context.Background()
	for _, titulo := range []string{"primera", "segunda", "tercera"} {
		if _, err := repo.Create(ctx, models.CreateTaskInput{Title: titulo}); err != nil {
			t.Fatal(err)
		}
	}
	tareas, err := repo.FetchAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tareas) != 3 || tareas[0].Title != "tercera" || tareas[2].Title != "primera" {
		t.Errorf("orden incorrecto: %+v", tareas)
	}
}

func TestFetchAllVacioNoEsNil(t *testing.T) {
	repo := nuevoRepo(t)
	tareas, err := repo.FetchAll(context.Background())
	if err != nil || tareas == nil || len(tareas) != 0 {
		t.Errorf("se esperaba slice vacío no nulo: %v %v", tareas, err)
	}
}

// Una consulta con el contexto ya cancelado debe fallar enseguida.
func TestRespetaLaCancelacionDelContexto(t *testing.T) {
	repo := nuevoRepo(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(time.Millisecond)

	if _, err := repo.FetchAll(ctx); err == nil {
		t.Error("se esperaba un error con el contexto vencido")
	}
}
