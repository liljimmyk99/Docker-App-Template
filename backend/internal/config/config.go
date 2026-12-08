// Package config loads the API's settings from environment variables, the
// only place configuration comes from (12-factor). docker-compose.yml sets
// them in containers; scripts/lib.sh sets them for a native run. Secrets come
// from the environment only and are never committed.
package config

import (
	"fmt"
	"strconv"
)

// Config holds runtime settings.
type Config struct {
	// Port is the HTTP port inside the container (PORT, default 8080).
	Port int
	// DBPath is the SQLite file (DB_PATH). It must be on a volume.
	DBPath string
	// LogLevel is debug, info, warn or error (LOG_LEVEL, default info).
	LogLevel string
	// BackupDir is where nightly snapshots go (BACKUP_DIR); empty turns
	// backups off.
	BackupDir string
	// Version is stamped at build time (see Version below).
	Version string
	// TestMode is APP_TEST_MODE=1, set only by the e2e stack and the local
	// demo script. Any test-only relaxation must require it (docs/security.md).
	TestMode bool
}

// Version is overridden at build time:
// -ldflags "-X github.com/liljimmyk99/template-app/backend/internal/config.Version=..."
var Version = "dev"

// Load reads configuration using getenv (os.Getenv in main, a map in tests).
func Load(getenv func(string) string) (Config, error) {
	c := Config{Port: 8080, DBPath: "/data/app.db", LogLevel: "info", Version: Version}
	if v := getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return c, fmt.Errorf("invalid PORT %q", v)
		}
		c.Port = p
	}
	if v := getenv("DB_PATH"); v != "" {
		c.DBPath = v
	}
	c.BackupDir = getenv("BACKUP_DIR")
	c.TestMode = getenv("APP_TEST_MODE") == "1"
	if v := getenv("LOG_LEVEL"); v != "" {
		switch v {
		case "debug", "info", "warn", "error":
			c.LogLevel = v
		default:
			return c, fmt.Errorf("invalid LOG_LEVEL %q", v)
		}
	}
	return c, nil
}
