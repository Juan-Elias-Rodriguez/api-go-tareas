# API de tareas en Go (Neon Postgres + Docker)

Pre-entrega 2 de *APIs Rápidas y Concurrentes con Go* (Coderhouse).
API REST que guarda y recupera tareas en Postgres (Neon) con `pgx/v5` y `pgxpool`.

## Estructura
```
cmd/api/main.go                       punto de entrada, cierre ordenado
internal/config/                      configuración desde variables de entorno
internal/models/                      structs de datos (Task)
internal/repository/                  acceso a Postgres con pgxpool
internal/handlers/                    capa HTTP
Dockerfile                            build multietapa (golang:alpine -> alpine)
docker-compose.yml                    servicio de la API (+ base local opcional)
```

## Endpoints
| Método | Ruta | Descripción | Códigos |
|---|---|---|---|
| POST | `/tasks` | Crea una tarea (`{"title": "...", "description": "..."}`) | 201, 400, 500 |
| GET | `/tasks` | Lista todas las tareas | 200, 500 |
| GET | `/tasks/{id}` | Devuelve una tarea | 200, 400, 404, 500 |
| GET | `/health` | Estado de la API y de la base | 200, 503 |

## Cómo ejecutarla con Docker
1. Copiá el archivo de ejemplo y completá tu cadena de conexión de Neon:
   ```bash
   cp .env.example .env
   ```
   En `.env` poné `DB_URL=postgres://usuario:password@ep-xxxx.region.aws.neon.tech/neondb?sslmode=verify-full`.
   El `.env` está en `.gitignore`: no se sube a Git.
2. Levantá la API:
   ```bash
   docker compose up --build
   ```
3. Probala:
   ```bash
   curl -X POST localhost:8080/tasks -d '{"title":"Mi primera tarea","description":"hola"}'
   curl localhost:8080/tasks
   curl localhost:8080/tasks/1
   ```

### Probar sin Neon (base local)
Poné en `.env`: `DB_URL=postgres://postgres:postgres@db-local:5432/tareas?sslmode=disable`
y levantá con el perfil local:
```bash
docker compose --profile local up --build
```

## Cómo ejecutarla sin Docker
```bash
cp .env.example .env     # completar DB_URL
go run ./cmd/api
go test ./...            # con TEST_DB_URL definida también corre las pruebas con base real
```

## Decisiones
- **Context en todas las consultas:** los handlers pasan `r.Context()` al repositorio, así una petición cancelada o con timeout cancela la consulta.
- **Cierre ordenado:** ante `SIGINT`/`SIGTERM` el servidor deja de aceptar peticiones, termina las en curso (`Shutdown`) y recién después se cierra el pool.
- **Errores idiomáticos:** `ErrNotFound` del repositorio se traduce a 404; los errores internos se registran y devuelven 500 sin detalles.
- **Seguridad:** la cadena de conexión solo viene del entorno; si apunta a Neon exige `sslmode=verify-full`; los mensajes de error no incluyen credenciales; la imagen corre con un usuario sin privilegios.
