# Multi-stage build for implant
FROM golang:1.21-alpine AS builder

# Install development dependencies
WORKDIR /app
RUN apk add --no-cache openssl ca-certificates

# Copy source code
COPY go.mod ./
RUN go mod download
COPY main.go .

# Build implant binary with lab tags
RUN go build -tags lab -o implant_lab main.go

# Final image - minimal
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates openssl

# Working directory
WORKDIR /app

# Copy built binary
COPY --from=builder /app/implant_lab .

# Create directories for reports and certificates
RUN mkdir -p ./lab_reports ./certs

# Copy entrypoint script
COPY docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

# Default command
ENTRYPOINT ["./docker-entrypoint.sh"]