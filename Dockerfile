# ============================================================
# RelayHub Server — Multi-stage Docker Build
# Produces a minimal distroless image (~15MB)
# ============================================================

# Stage 1: Build
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
    -o /build/relayhub \
    ./cmd/relayhub

# Stage 2: Runtime
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="RelayHub"
LABEL org.opencontainers.image.description="Lightweight real-time communication server"
LABEL org.opencontainers.image.source="https://github.com/relayhub/relayhub"
LABEL org.opencontainers.image.licenses="MIT"

COPY --from=builder /build/relayhub /relayhub
COPY --from=builder /build/config.yaml /config.yaml

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/relayhub"]
CMD ["--config", "/config.yaml"]
