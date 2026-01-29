# -------- Build stage --------
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install sqlite build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copy go mod files first (cache layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build (CGO ENABLED for sqlite)
RUN go build -o wallet-app

# -------- Runtime stage --------
FROM alpine:latest

WORKDIR /app

# Install sqlite runtime lib
RUN apk add --no-cache sqlite-libs

COPY --from=builder /app/wallet-app .

EXPOSE 8080

CMD ["./wallet-app"]
