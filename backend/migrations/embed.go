// Package migrations embeds the numbered SQL migration files into the binary,
// so the image needs nothing but /api. store.Migrate applies them on start.
//
// Rules (backend/AGENTS.md): one new file per schema change, named
// NNNN_short_name.sql with the next number; never edit a file that has been
// applied anywhere. Start a file with `-- migrate: rebuild` when it rebuilds a
// table (see internal/store/db.go).
package migrations

import "embed"

// FS holds every NNNN_name.sql migration.
//
//go:embed *.sql
var FS embed.FS
