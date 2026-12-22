# Build stage
FROM golang:1.27.5-alpine AS builder

ARG SERVICE
WORKDIR /app

# Cache Go modules first
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build the requested binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/service ./cmd/${SERVICE}

# Runtime stage (minimal image)
FROM alpine:3.21
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/bin/service ./service

ENTRYPOINT ["./service"]
