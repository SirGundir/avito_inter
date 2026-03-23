# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /build

ARG APP_CMD=./cmd/api

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ${APP_CMD}

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/main .
COPY --from=builder /build/api.yaml ./api.yaml
COPY --from=builder /build/migrations ./migrations

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
