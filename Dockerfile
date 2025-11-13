# Stage 1: Build the Go application
FROM golang:1.25.3-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files to the workspace
COPY go.mod go.sum ./

# Download Go module dependencies
RUN go mod download

# Copy the entire application source code to the workspace
COPY . .

# Build the Go application with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o main ./cmd/api

# Stage 2: Create a minimal runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Set the working directory inside the container
WORKDIR /app

# Create non-root user first
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy timezone data and certificates
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the built Go application from the builder stage
COPY --from=builder /app/main .

# Copy migration files
COPY --from=builder /app/cmd/migrations ./cmd/migrations

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to the non-root user
USER appuser

# Set environment variables
ENV PORT=6767 \
    ENV=production \
    LOG_LEVEL=info 

# Expose the application port
EXPOSE 6767

# Add health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:6767/health || exit 1

# Command to run the executable
CMD ["./main"]