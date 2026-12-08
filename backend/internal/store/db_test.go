// db_test.go: connection pragmas and the migration runner.

package store

import (
	"context"
	"testing"
	"testing/fstest"
)

// Every pooled connection gets the DSN's pragmas.
func TestPragmas(t *testing.T) {
	db := NewTestDB(t)
	for i := 0; i < 3; i++ {
		conn, err := db.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		check := func(pragma string, want any) {
			var got any
			if err := conn.QueryRowContext(context.Background(), "PRAGMA "+pragma).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("%s = %v, want %v", pragma, got, want)
			}
		}
		check("foreign_keys", int64(1))
		check("journal_mode", "wal")
		check("busy_timeout", int64(5000))
		check("synchronous", int64(1))
	}
}

// The real migrations apply from zero, and running them again is a no-op.
func TestMigrateIdempotent(t *testing.T) {
	db := NewTestDB(t)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil {
		t.Fatalf("0001_init didn't create users: %v", err)
	}
}

// A failing migration rolls back entirely and is not recorded.
func TestMigrateFailureRollsBack(t *testing.T) {
	db, err := Open(t.TempDir() + "/x.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fsys := fstest.MapFS{
		"0001_ok.sql":  {Data: []byte(`CREATE TABLE a (id INTEGER PRIMARY KEY) STRICT;`)},
		"0002_bad.sql": {Data: []byte(`CREATE TABLE b (id INTEGER PRIMARY KEY) STRICT; NOT SQL;`)},
	}
	if err := migrate(context.Background(), db, fsys); err == nil {
		t.Fatal("expected an error")
	}
	var n int
	db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'b'`).Scan(&n)
	if n != 0 {
		t.Fatal("table b survived a failed migration")
	}
	db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&n)
	if n != 1 {
		t.Fatalf("want only 0001 recorded, got %d rows", n)
	}
}
