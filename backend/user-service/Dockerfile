# Build stage
FROM golang:1.26.11-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o user-service ./cmd/user-service

# Final stage
FROM alpine:3.22

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates curl \
    && addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder --chown=10001:10001 /app/user-service .

# Expose port
EXPOSE 8082

USER 10001:10001

# Run the application
CMD ["./user-service"] 