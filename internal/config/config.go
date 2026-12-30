// Package config carga la configuración de la API desde variables de entorno.
package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config agrupa toda la configuración de la API.
type Config struct {
	Port        string
	DatabaseURL string
}

// Load lee la configuración. Si existe un archivo .env lo usa (desarrollo
// local); si no existe no es un error: en producción y en Docker las
// variables las inyecta el entorno.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("aviso: no se cargó .env (%v); se usan las variables del sistema", err)
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("la variable DB_URL es obligatoria")
	}
	if err := validateDatabaseURL(dbURL); err != nil {
		return nil, err
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("PORT inválido %q: debe ser un número entre 1 y 65535", port)
	}

	return &Config{Port: port, DatabaseURL: dbURL}, nil
}

// validateDatabaseURL exige conexión TLS completa cuando el destino es Neon.
// El mensaje de error no incluye la URL para no filtrar credenciales.
func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("DB_URL no es una URL válida")
	}
	if strings.HasSuffix(u.Hostname(), ".neon.tech") && u.Query().Get("sslmode") != "verify-full" {
		return fmt.Errorf("DB_URL apunta a Neon: debe incluir sslmode=verify-full")
	}
	return nil
}
