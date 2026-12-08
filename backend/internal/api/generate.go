// Package api holds the Go types and server interface generated from
// /api/openapi.yaml, the single source of truth for request and response shapes.
//
// Do not edit openapi.gen.go. Change the spec, then run `make generate` (from
// the repo root or /backend). internal/http.Server implements the generated
// StrictServerInterface; the compiler then refuses to build until every
// operation in the spec has a handler.
package api

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../api/openapi.yaml
