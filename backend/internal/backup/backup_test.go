// backup_test.go: snapshots are valid, pruned to Keep, and never left half-written.

package backup

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/store"
)

// A snapshot opens as a valid, migrated database.
func TestRunWritesAValidSnapshot(t *testing.T) {
	db := store.NewTestDB(t)
	dir := t.TempDir()
	s, err := Run(context.Background(), db, dir, time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(s.Path) != "app-20260102T030000Z.db" || s.Size == 0 {
		t.Fatalf("%+v", s)
	}
	snap, err := store.Open(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	var n int
	if err := snap.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&n); err != nil || n == 0 {
		t.Fatalf("snapshot has no migrations: %d %v", n, err)
	}
}

// Only the newest Keep snapshots survive.
func TestRunPrunes(t *testing.T) {
	db := store.NewTestDB(t)
	dir := t.TempDir()
	start := time.Date(2026, 1, 1, 3, 0, 0, 0, time.UTC)
	for i := range Keep + 3 {
		if _, err := Run(context.Background(), db, dir, start.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := List(dir)
	if len(all) != Keep || !all[0].At.Equal(start.AddDate(0, 0, Keep+2)) {
		t.Fatalf("kept %d, newest %v", len(all), all[0].At)
	}
}

// A failed run leaves no partial file behind.
func TestFailedRunLeavesNoTemp(t *testing.T) {
	db := store.NewTestDB(t)
	db.Close() // every query now fails
	dir := t.TempDir()
	if _, err := Run(context.Background(), db, dir, time.Now()); err == nil {
		t.Fatal("expected an error")
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 0 {
		t.Fatalf("left %d files", len(ents))
	}
}

func TestNextRun(t *testing.T) {
	before := time.Date(2026, 1, 2, 2, 59, 0, 0, time.UTC)
	after := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	if got := NextRun(before, 3); !got.Equal(after) {
		t.Fatal(got)
	}
	if got := NextRun(after, 3); !got.Equal(after.AddDate(0, 0, 1)) {
		t.Fatal(got)
	}
}
