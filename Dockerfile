# Build stage.
FROM golang:1.26.3-alpine AS builder

# Set working directory.
WORKDIR /app

# Copy dependency files.
COPY go.mod go.sum ./

# Download Go dependencies.
RUN go mod download

# Copy source code.
COPY . .

# Build application binary.
RUN go build -o stocks-api .

# Runtime stage.
FROM alpine:latest

# Set working directory.
WORKDIR /root/

# Copy binary from builder stage.
COPY --from=builder /app/stocks-api .

# Expose application port.
EXPOSE 8080

# Start the application.
CMD ["./stocks-api"]