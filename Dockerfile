# -------------------------
# Build stage
# -------------------------
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git gcc musl-dev sqlite-dev

WORKDIR /app

# Dependencies (cached layer)
COPY go.mod go.sum ./
RUN go mod download

# Source code
COPY . .

# Build binary
RUN CGO_ENABLED=1 GOOS=linux go build -o server .

# -------------------------
# Runtime stage
# -------------------------
FROM alpine:latest

RUN apk add --no-cache ca-certificates sqlite-libs

WORKDIR /app

# App binary
COPY --from=builder /app/server .

# Templates (IMPORTANT FIX)
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
# Env file (only if your app requires godotenv.Load())
COPY .env .

EXPOSE 8080

CMD ["./server"]
