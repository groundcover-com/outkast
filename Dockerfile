# Multi-stage Dockerfile for Outkast
# Stage 1: Build Frontend
FROM node:18-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy frontend package files
COPY frontend/package*.json ./

# Install dependencies
RUN npm ci

# Copy frontend source
COPY frontend/ ./

# Build frontend
RUN npm run build

# Stage 2: Build Backend
FROM golang:1.25-alpine AS backend-builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copy go mod files
COPY backend/go.mod backend/go.sum ./

# Download dependencies
RUN go mod download

# Copy entire backend directory
COPY backend/ ./

# Set build environment for SQLite on Alpine
ENV CGO_ENABLED=1
ENV GOOS=linux
ENV CGO_CFLAGS="-D_LARGEFILE64_SOURCE"

# Build API server
RUN go build -tags "sqlite_omit_load_extension" -ldflags="-s -w" -o /bin/api ./cmd/api/main.go

# Build Scraper service
RUN go build -tags "sqlite_omit_load_extension" -ldflags="-s -w" -o /bin/scraper ./cmd/scraper/main.go

# Stage 3: Final Runtime Image
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite-libs sqlite wget

WORKDIR /app

# Copy built binaries from backend builder
COPY --from=backend-builder /bin/api /app/api
COPY --from=backend-builder /bin/scraper /app/scraper

# Copy migrations
COPY backend/internal/db/migrations /app/migrations

# Copy built frontend from frontend builder
COPY --from=frontend-builder /app/frontend/dist /app/frontend/dist

# Create data directory for database
RUN mkdir -p /app/data

# Create startup script
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

# Environment variables
ENV DATABASE_PATH=/app/data/outkast.db
ENV PORT=9090
ENV LOG_LEVEL=info
ENV SCRAPER_INTERVAL=300

# Expose port
EXPOSE 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:9090/api/health || exit 1

# Run both services
ENTRYPOINT ["/app/docker-entrypoint.sh"]

