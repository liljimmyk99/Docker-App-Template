# syntax=docker/dockerfile:1
# The web image: the React app built by Vite, served as static files by a
# small Caddy running as a non-root user. Built by docker-compose.yml and CI.
# Base images are pinned by digest; Dependabot bumps them.

# ── Build stage ──────────────────────────────────────────────────────────
FROM node:26.14-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS build
WORKDIR /src
# Dependencies first, so this layer is cached until the lockfile changes.
COPY package.json package-lock.json .npmrc ./
RUN npm ci
COPY . .
# "/" unless the stack serves the app under a sub-path (BASE_PATH in compose).
ARG BASE_PATH=/
RUN BASE_PATH="$BASE_PATH" npm run build

# ── Runtime stage ────────────────────────────────────────────────────────
# Static files served by Caddy, which also forwards /v1 and /healthz to the
# API container so the app is one origin (web/Caddyfile).
FROM caddy:2.11-alpine@sha256:78bd35025c7ba85961dd149ae670315129954e77abe2383ac47c89106b35ade9
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/dist /srv
# Runs as a non-root user (uid 10001). Caddy's /config and /data are its own,
# so it also works without the tmpfs mounts docker-compose.yml puts there.
RUN addgroup -S -g 10001 web && adduser -S -D -H -u 10001 -G web web \
    && chown -R web:web /config /data
USER web
EXPOSE 8080
