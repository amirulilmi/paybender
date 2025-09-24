# =============================================================================
# Multi-stage Production Dockerfile for PayBender Backend
# Optimized for security, performance, and minimal attack surface
# =============================================================================

# -----------------------------------------------------------------------------
# Stage 1: Build Environment
# -----------------------------------------------------------------------------
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    ca-certificates \
    tzdata \
    gcc \
    musl-dev

# Set working directory
WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build arguments
ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME} -X main.gitCommit=${GIT_COMMIT}" \
    -a -installsuffix cgo \
    -o paybender-api \
    ./cmd/api/

# Build migration tool
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o paybender-migrate \
    ./cmd/migration/

# Build seeder tool
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o paybender-seed \
    ./cmd/seeder/

# -----------------------------------------------------------------------------
# Stage 2: Runtime Environment
# -----------------------------------------------------------------------------
FROM alpine:3.18 AS runtime

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    curl \
    && update-ca-certificates

# Create non-root user for security
RUN addgroup -g 1001 -S paybender && \
    adduser -u 1001 -S paybender -G paybender

# Set working directory
WORKDIR /app

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binaries from builder stage
COPY --from=builder /build/paybender-api /app/
COPY --from=builder /build/paybender-migrate /app/
COPY --from=builder /build/paybender-seed /app/

# Copy configuration files
COPY --chown=paybender:paybender configs/ /app/configs/
COPY --chown=paybender:paybender migrations/ /app/migrations/

# Create necessary directories
RUN mkdir -p /app/logs /app/tmp && \
    chown -R paybender:paybender /app

# Switch to non-root user
USER paybender

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Set environment variables
ENV GIN_MODE=release
ENV TZ=UTC
ENV APP_ENV=production

# Default command
CMD ["/app/paybender-api"]

# Labels for metadata
LABEL maintainer="PayBender Team <dev@paybender.com>" \
      version="${VERSION}" \
      description="PayBender Payment Gateway Aggregator API" \
      org.opencontainers.image.title="PayBender API" \
      org.opencontainers.image.description="Production-ready payment gateway aggregator" \
      org.opencontainers.image.vendor="PayBender" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${BUILD_TIME}" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.source="https://github.com/paybender/backend" \
      org.opencontainers.image.documentation="https://docs.paybender.com" \
      org.opencontainers.image.licenses="MIT"