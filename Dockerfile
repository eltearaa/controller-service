# ---------- Stage 1: Build ----------
FROM golang:alpine AS builder

# Install dependencies untuk build
RUN apk update && apk add --no-cache git

WORKDIR /app

# Copy semua source code
COPY . .

# Download dependencies dan vendor
RUN go mod tidy && go mod vendor

# Build binary statically
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=vendor -o controller-service .

# ---------- Stage 2: Runtime ----------
FROM alpine:latest AS final

WORKDIR /app

# Copy hasil build dari stage builder
COPY --from=builder /app/docs /app/docs
COPY --from=builder /app/internal/infrastructure/database/migration /app/internal/infrastructure/database/migration
COPY --from=builder /app/controller-service .

RUN chmod +x ./controller-service

# Jalankan binary
CMD ["./controller-service", "server"]

EXPOSE 8080