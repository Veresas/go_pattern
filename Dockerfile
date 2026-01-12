# syntax=docker/dockerfile:1.6

FROM golang:1.24-alpine AS builder
WORKDIR /app

# Install build deps
RUN apk add --no-cache ca-certificates tzdata git build-base

# Cache modules
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download -x

# Copy source
COPY . .

# Build statically linked binary
# TODO: Замените service-name на имя вашего сервиса
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/service-name ./cmd/service-name

FROM gcr.io/distroless/static:nonroot AS runtime
WORKDIR /

# Copy binary
COPY --from=builder /out/service-name /service-name

# Copy migrations if they exist
COPY --from=builder /app/migrations /migrations

# Set default port
ENV PORT=8080

# Run as non-root user
USER nonroot:nonroot

ENTRYPOINT ["/service-name"]
