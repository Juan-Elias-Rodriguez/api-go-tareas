// Comando api: punto de entrada de la API de tareas.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"api-go-tareas/internal/config"
	"api-go-tareas/internal/handlers"
	"api-go-tareas/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("error: %v", err)
	}
}

// run arma la aplicación y bloquea hasta recibir una señal de apagado.
// Está separada de main para que los defer (cerrar el pool) siempre se
// ejecuten: log.Fatal termina el proceso sin correrlos.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx se cancela con Ctrl+C o con SIGTERM (docker stop).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(startCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := repository.NewTaskRepository(pool)
	if err := repo.Ping(startCtx); err != nil {
		return err
	}
	if err := repo.EnsureSchema(startCtx); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handlers.NewTaskHandler(repo).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("API escuchando en http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Println("señal de apagado recibida; cerrando de forma ordenada...")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	log.Println("servidor detenido; se cierra el pool de conexiones")
	return nil
}
