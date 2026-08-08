# ── Stage 1: builder ──────────────────────────────────
FROM golang:1.25.0-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/server

# ── Stage 2: final image ───────────────────────────────
FROM gcr.io/distroless/static-debian12

USER nonroot:nonroot

# copy the binary
COPY --from=builder /app/server /server

# copy migrations folder — needed at runtime for golang-migrate
COPY --from=builder /app/migrations /migrations

EXPOSE 8080

ENTRYPOINT ["/server"]