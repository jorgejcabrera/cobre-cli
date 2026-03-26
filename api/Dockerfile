# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy dependency manifests first to leverage layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a static, stripped binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o cobre-api ./cmd

# Runtime stage — minimal image with CA certificates for AWS SDK TLS
FROM alpine:3
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /build/cobre-api .

EXPOSE 8080
ENTRYPOINT ["./cobre-api"]
