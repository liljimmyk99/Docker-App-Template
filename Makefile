# One-command entry points for the checks. CI (.github/workflows/ci.yml) runs
# the same steps, job by job. Run `make check` before opening a pull request.
.PHONY: generate check-generate api-lint backend-check web-check check scan up down

# The Redocly CLI version both here and CI use; bump them together.
REDOCLY := npx --yes @redocly/cli@2.75.0

# Regenerate the Go server types and the web client types from api/openapi.yaml.
# Run after every spec change, then commit the spec and generated files together.
generate:
	$(MAKE) -C backend generate
	cd web && npm run gen:api

# Fails if either side's generated code is stale (CI runs this on every PR).
check-generate:
	$(MAKE) -C backend check-generate
	cd web && npm run check:api

# Lints the OpenAPI spec; warnings fail too (api/redocly.yaml).
api-lint:
	cd api && $(REDOCLY) lint

backend-check:
	cd backend && go vet ./... && go test ./...

web-check:
	cd web && npm run lint && npm run typecheck && npm test

# The PR checks, locally.
check: api-lint backend-check web-check check-generate

# Dependency vulnerability scans (CI's security job). Image scanning needs
# Trivy and runs in CI.
scan:
	cd backend && go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
	cd web && npm audit --omit=dev --audit-level=high
	cd e2e && npm audit --audit-level=high

# Build and start the stack named by COMPOSE_FILE (docker-compose.yml by default).
up:
	docker compose up -d --build --wait

down:
	docker compose down
