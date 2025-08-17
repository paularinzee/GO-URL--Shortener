# ---------- Build stage ----------
FROM golang:1.22-alpine AS builder

# Install git (needed for some go deps)
RUN apk add --no-cache git

WORKDIR /build

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary (output -> /build/main)
RUN go build -o main .

# ---------- Runtime stage ----------
FROM alpine:3.20

# Install CA certs (needed for HTTPS calls)
RUN apk add --no-cache ca-certificates tzdata

# Create app directory & non-root user
WORKDIR /app
RUN adduser -D -g '' appuser

# Copy binary from builder
COPY --from=builder /build/main /app/main

# Switch to non-root
USER appuser

EXPOSE 3000

CMD ["./main"]
