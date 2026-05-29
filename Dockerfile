# ── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy module files first so Docker can cache the dependency download layer.
COPY go.mod ./
RUN go mod download

# Copy source and compile a statically linked binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o orders-api .

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────
FROM alpine:3.19

# ca-certificates is needed for any outbound TLS calls the binary may make.
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/orders-api .

EXPOSE 8080

ENTRYPOINT ["./orders-api"]
