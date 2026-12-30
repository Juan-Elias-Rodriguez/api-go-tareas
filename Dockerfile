# ---- Etapa 1: compilar ----
FROM golang:1.24-alpine AS builder
WORKDIR /src

# Primero las dependencias: la capa se reutiliza si go.mod/go.sum no cambian.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Binario estático (sin CGO) para poder correr en una imagen mínima.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- Etapa 2: imagen final liviana ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app
USER app
COPY --from=builder /out/api /usr/local/bin/api

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
