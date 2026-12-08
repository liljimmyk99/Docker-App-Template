// Command api is the Template App API server. It only wires packages
// together; behaviour lives in internal/.
//
// Subcommands (run inside the container as `docker compose exec api /api <cmd>`):
//
//	api                serve (runs migrations first); the default
//	api serve          same
//	api migrate        apply pending migrations and exit
//	api healthcheck    probe the local /healthz (the container HEALTHCHECK: distroless has no curl)
//	api backup now     take a snapshot into BACKUP_DIR now
//
// TODO(new-app): add `api user add|set-password` when the app gets sign-in
// (see Plate-Pusher's cmd/api/user.go).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/liljimmyk99/template-app/backend/internal/backup"
	"github.com/liljimmyk99/template-app/backend/internal/config"
	apihttp "github.com/liljimmyk99/template-app/backend/internal/http"
	"github.com/liljimmyk99/template-app/backend/internal/logging"
	"github.com/liljimmyk99/template-app/backend/internal/store"
)

// backupHour is when the nightly snapshot is taken, in UTC.
const backupHour = 3

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	// healthcheck runs every 10 s; keep it free of logging and database work.
	if cmd == "healthcheck" {
		return healthcheck(cfg.Port)
	}
	log := logging.New(os.Stdout, cfg.LogLevel)
	// Handlers and middleware log through slog's default, so it must be the
	// redacting JSON logger too.
	slog.SetDefault(log)

	switch cmd {
	case "", "serve":
		return serve(cfg, log)
	case "migrate":
		db, err := store.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer db.Close()
		return store.Migrate(context.Background(), db)
	case "backup":
		return backupNow(cfg, os.Args[2:])
	}
	return fmt.Errorf("unknown command %q (want serve, migrate, healthcheck or backup)", cmd)
}

func serve(cfg config.Config, log *slog.Logger) error {
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	// Migrations run before the server listens; a failure stops the API.
	if err := store.Migrate(context.Background(), db); err != nil {
		return err
	}

	// ctx ends on Ctrl-C or `docker stop` (SIGTERM), which starts a graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.BackupDir != "" {
		go backup.Schedule(ctx, db, cfg.BackupDir, backupHour, time.Now, log)
	} else {
		log.Warn("backups are off: BACKUP_DIR is not set")
	}

	srv := &http.Server{
		Addr:        fmt.Sprintf(":%d", cfg.Port),
		Handler:     apihttp.NewRouter(apihttp.Deps{Version: cfg.Version, DB: db, Data: db, Now: time.Now}),
		BaseContext: func(net.Listener) context.Context { return ctx },
		// Slow clients are cut off (Slowloris). No WriteTimeout: the router
		// sets a write deadline per request (internal/http/limits.go).
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		// The standard library's own error lines, without their free text.
		ErrorLog: logging.ServerErrorLog(log),
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	log.Info("listening", "port", cfg.Port, "version", cfg.Version)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// backupNow is `api backup now`: one snapshot into BACKUP_DIR, then the usual
// pruning. Safe while the server runs (WAL).
func backupNow(cfg config.Config, args []string) error {
	if len(args) != 1 || args[0] != "now" {
		return errors.New("usage: api backup now")
	}
	if cfg.BackupDir == "" {
		return errors.New("backups are off: set BACKUP_DIR")
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	s, err := backup.Run(context.Background(), db, cfg.BackupDir, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("wrote %s (%d bytes)\n", s.Path, s.Size)
	return nil
}

// healthcheck probes the local /healthz; used by the container HEALTHCHECK
// because the distroless image has no wget or curl.
func healthcheck(port int) error {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", port))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %d", resp.StatusCode)
	}
	return nil
}
