# Backend tasks. The root Makefile calls these; CI runs `make check-generate`.
.PHONY: generate check-generate test run

# Regenerate Go types and the server interface from ../api/openapi.yaml
# (oapi-codegen, pinned as a `tool` in go.mod; see internal/api/generate.go).
generate:
	go generate ./internal/api/...

# Fails if the generated code is out of date with the spec.
check-generate: generate
	git diff --exit-code -- internal/api

test:
	go vet ./... && go test ./...

# Runs the API natively on :8080 with a throwaway database in ../.local/.
# scripts/web.sh does this plus the web app; this is the API alone.
run:
	mkdir -p ../.local
	PORT=8080 DB_PATH=../.local/dev.db go run ./cmd/api
