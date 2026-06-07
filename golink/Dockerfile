# syntax=docker/dockerfile:1

# ── Stage 1: Build ────────────────────────────────────────────
# We use the full Go image here — it has the compiler and all build tools.
# This image is ~300MB but it never ships to production.

FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy dependency files FIRST — before source code.
# Docker builds in layers. If go.mod/go.sum haven't changed,
# Docker reuses the cached layer and skips re-downloading modules.
# This makes rebuilds fast when you only change source code.
COPY go.mod go.sum ./
RUN go mod download


# Now copy source code.
# This layer invalidates on every code change, but that's fine —
# module download (above) is already cached.
COPY . .


# Build a statically linked binary.
# CGO_ENABLED=0 — disable C bindings, produce a pure Go binary
# GOOS=linux    — target Linux (even if you're building on Mac/Windows)
# -ldflags="-w -s" — strip debug info and symbol table, reduces binary size
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /app/server \
    ./cmd/api




# ── Stage 2: Runtime ──────────────────────────────────────────
# distroless has no shell, no package manager, no OS tools.
# Just enough to run a static binary.
# The final image is ~10MB vs ~300MB for the builder.
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Copy ONLY the compiled binary from the builder stage.
# Nothing else from the 300MB builder makes it into this image.
COPY --from=builder /app/server .


# Run as non-root user — UID 65532 is "nonroot" in distroless.
# Root inside a container can mean root on the host if the container escapes.
# This is a hard requirement in most production K8s clusters.
USER 65532:65532

EXPOSE 8080


# ENTRYPOINT — the command that runs when the container starts.
# Using array form (not string form) to avoid a shell wrapper process.
ENTRYPOINT ["/app/server"]

