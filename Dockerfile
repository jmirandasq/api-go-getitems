# Build stage
FROM golang:1.24-alpine AS builder

# Install git (needed for go mod download)
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/api

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN adduser -D -s /bin/sh apiuser

WORKDIR /home/apiuser

# Copy binary from builder stage
COPY --from=builder /app/api-server .

# Copy resources directory
COPY --from=builder /app/internal/resources ./internal/resources

# Change ownership to non-root user
RUN chown -R apiuser:apiuser /home/apiuser

# Switch to non-root user
USER apiuser

# Expose port (default 8080, configurable via ENV)
EXPOSE 8080

# Set default environment variables
ENV LOG_LEVEL=INFO
ENV PORT=8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:${PORT}/health || exit 1

# Command to run
CMD ["./api-server"]