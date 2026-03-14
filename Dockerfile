# ── Stage 1: build ────────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

# ca-certificates for TLS if ever needed; tzdata for time zones
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

# Download dependencies first (cached layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build a fully static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w -extldflags '-static'" -o apizipcodes .

# ── Stage 2: runtime ──────────────────────────────────────────────────────────
FROM scratch

# Copy timezone data and CA certs from builder
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary
COPY --from=builder /build/apizipcodes /apizipcodes

# The XML data is mounted as a volume — no hardcoded paths in the image
# Default path (override with DATA_PATH env var)
ENV DATA_PATH=/data/CPdescarga.xml
ENV PORT=8080
ENV HOST=0.0.0.0
ENV TZ=America/Mexico_City

EXPOSE 8080

ENTRYPOINT ["/apizipcodes"]
