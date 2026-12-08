# Backups

## What happens automatically

The API takes a snapshot of its SQLite database every night at 03:00 UTC, and once on start if the newest is more than a day old (`backend/internal/backup`). It uses `VACUUM INTO`, which is safe while the app runs, writes under a temporary name and renames it when complete, and keeps the newest **14**. Files are named `app-<UTC time>.db`.

They go to `/backups` in the API container: the `api-backups` volume by default, or `BACKUP_HOST_DIR` on the server (`/srv/template-app/backups`, on the encrypted volume).

## Take one now

```bash
docker compose exec api /api backup now
```

## Copy them off the server

Snapshots on the same disk don't survive losing the disk. Copy the folder somewhere else on a schedule (a host task, outside the app), for example a nightly cron:

```bash
rsync -a --delete /srv/template-app/backups/ backup-host:/backups/template-app/
```

<!-- TODO(new-app): record where this app's copies go, and how they're encrypted at the destination. -->

Penny-Pincher's `internal/backup` shows a heavier variant (age-encrypted, uploaded to an S3-compatible bucket) if an app needs off-site backups built in.

## Restore

1. Stop the API: `docker compose stop api`.
2. Copy the current database aside (in case you need it): `cp /srv/template-app/data/app.db /srv/template-app/data/app.db.before-restore`.
3. Put the snapshot in place, removing the WAL files so SQLite doesn't replay them over it:

   ```bash
   cp /srv/template-app/backups/app-20260102T030000Z.db /srv/template-app/data/app.db
   rm -f /srv/template-app/data/app.db-wal /srv/template-app/data/app.db-shm
   sudo chown 65532:65532 /srv/template-app/data/app.db
   ```

4. Start it: `docker compose start api`, then check `docker compose ps` is healthy and the data looks right.

(With the default volumes instead of `/srv`, do the same with `docker compose cp` or a throwaway container mounting both volumes.)

**Test a restore** before relying on backups, and again at every hardening milestone (e2e/AGENTS.md, manual checklist).
