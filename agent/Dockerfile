# Multi-stage build for agent server
FROM golang:1.21-alpine AS builder

# Install development dependencies
WORKDIR /app
RUN apk add --no-cache openssl ca-certificates

# Copy source code
COPY go.mod ./
RUN go mod download
COPY main.go .

# Build agent binary
RUN go build -o agent_server main.go

# Final image - minimal
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates openssl netcat-openbsd

# Working directory
WORKDIR /app

# Copy built binary
COPY --from=builder /app/agent_server .

# Create directories for certificates and logs
RUN mkdir -p ./certs ./server-logs

# Copy entrypoint script
COPY docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

# Expose port
EXPOSE 8443

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD nc -z 127.0.0.1 8443 || exit 1

# Default command
ENTRYPOINT ["./docker-entrypoint.sh"]