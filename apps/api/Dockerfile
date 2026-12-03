# syntax=docker/dockerfile:1.7

# ---------------------------------------------------------------------------
# Dependency cache
# ---------------------------------------------------------------------------
FROM golang:1.26-alpine AS deps
WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download

# ---------------------------------------------------------------------------
# Development image (Air live reload)
# ---------------------------------------------------------------------------
FROM deps AS dev
RUN go install github.com/air-verse/air@v1.67.4
COPY . .
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

# ---------------------------------------------------------------------------
# Compile every CLI binary used by Compose
# ---------------------------------------------------------------------------
FROM deps AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# ---------------------------------------------------------------------------
# Minimal production runtime
# ---------------------------------------------------------------------------
FROM alpine:3.21 AS production
RUN apk add --no-cache ca-certificates tzdata wget \
 && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/api /app/api
COPY --from=builder /out/migrate /app/migrate
COPY --from=builder /out/admin /app/admin
COPY --from=builder /out/seed /app/seed
USER app
EXPOSE 8080
ENTRYPOINT ["/app/api"]

# ---------------------------------------------------------------------------
# Migration-only image target (used by `docker compose run migrate`)
# ---------------------------------------------------------------------------
FROM production AS migrate
ENTRYPOINT ["/app/migrate"]
