# syntax=docker/dockerfile:1
# The API image: a static Go binary on distroless (no shell, no package
# manager, runs as the nonroot user, uid 65532). Built by docker-compose.yml
# and by CI's docker and security jobs. Base images are pinned by digest;
# Dependabot bumps them (.github/dependabot.yml).

# ── Build stage ──────────────────────────────────────────────────────────
FROM golang:1.27-alpine@sha256:eb61c3873c97416fff0116553fff65d67a3549f72e11d9758849a689cdd8b523 AS build
WORKDIR /src
# Modules first, so this layer is cached until go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Shown by /healthz (docker-compose.yml passes APP_VERSION).
ARG VERSION=dev
# CGO off: modernc.org/sqlite is pure Go, so the binary is fully static.
# -trimpath and -s -w drop local paths and debug symbols from the binary.
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/liljimmyk99/template-app/backend/internal/config.Version=${VERSION}" \
    -o /out/api ./cmd/api
# distroless has no shell, so create the data and backup dirs here and copy them across.
RUN mkdir /data /backups

# ── Runtime stage ────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/api /api
# Owned by the nonroot user so a fresh volume mounted here is writable.
COPY --from=build --chown=65532:65532 /data /data
COPY --from=build --chown=65532:65532 /backups /backups
ENV PORT=8080
EXPOSE 8080
# `/api` serves; `/api migrate`, `/api healthcheck` and `/api backup now` are subcommands.
ENTRYPOINT ["/api"]
