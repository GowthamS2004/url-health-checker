# Stage 1: Build the Go binary
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Download dependencies first (cached so rebuilds are fast)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of your source code and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Stage 2: Tiny final image with just the compiled binary
FROM alpine:3.21
WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]