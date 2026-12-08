# Deploying to the Linux server

The same images run everywhere; only the Compose files and `.env` change. Pick a layout with `COMPOSE_FILE` in the server's `.env`.

| Layout | COMPOSE_FILE | HTTPS from |
|---|---|---|
| **A. Behind the shared host proxy** (several apps on one server) | `docker-compose.yml:docker-compose.prod.yml` | the host's Caddy |
| **B. Standalone** (this app owns 80/443) | `docker-compose.yml:docker-compose.prod.yml:docker-compose.proxy.yml` | the stack's own Caddy |
| **C. Home-LAN server** | B plus `docker-compose.lan.yml` | the stack's Caddy, internal CA |

## 1. One-time host setup

```bash
# The checkout (code, Compose files). "template-app" is your slug after scripts/new-app.sh.
sudo mkdir -p /opt/stacks && cd /opt/stacks
git clone <repo-url> template-app

# Data and secrets on the encrypted /srv volume, owned by the API image's user (uid 65532).
sudo install -d -m 700 /srv/template-app
sudo install -d -o 65532 -g 65532 -m 700 /srv/template-app/data
sudo install -d -o 65532 -g 65532 -m 700 /srv/template-app/backups

# .env lives on /srv; the checkout's .env is a symlink to it, so Compose reads it too.
sudo cp /opt/stacks/template-app/.env.example /srv/template-app/.env
sudo chmod 600 /srv/template-app/.env
ln -s /srv/template-app/.env /opt/stacks/template-app/.env
```

Then edit `/srv/template-app/.env`:

```bash
COMPOSE_FILE=docker-compose.yml:docker-compose.prod.yml   # layout A
BACKUP_HOST_DIR=/srv/template-app/backups
APP_VERSION=1.0.0
```

### Encrypted /srv

The database, `.env` and certificates live on `/srv`, an encrypted volume (LUKS) that is unlocked after each reboot (for example by the host's `srv-unlock` script). While it's locked, the `.env` symlink points at nothing and the stack can't start, so data is never served from an unencrypted disk. Plaintext copies must never land elsewhere: backups go to `/srv/template-app/backups` too.

## 2a. Layout A: behind the shared host proxy

The stack publishes the web container on `127.0.0.1:${WEB_PORT}` (8180 by default; give each app its own port in `.env`). The host's Caddy (outside this repo) imports the app's site block:

```caddy
# Its own hostname (tailnet name, or a DNS name pointing at the server):
template-app.example.ts.net {
	import /opt/stacks/template-app/deploy/template-app.caddy
}
```

or, on a path of a shared hostname. The site block uses site-level directives (`log`), so it can't sit inside a `handle_path`; the edge strips the path and hands the request to a loopback site that imports it:

```caddy
macmini {
	handle_path /template-app/* {
		reverse_proxy 127.0.0.1:8280
	}
}

# Loopback only: the edge above is the one public entry point.
http://127.0.0.1:8280 {
	bind 127.0.0.1
	import /opt/stacks/template-app/deploy/template-app.caddy
}
```

For the path form, also set `BASE_PATH=/template-app/` in `.env` so the web app is built to live under it. If the upstream port isn't 8180, set `APP_UPSTREAM=127.0.0.1:<port>` in the host Caddy's environment, or edit the import.

## 2b. Layout B: standalone with its own proxy

```bash
COMPOSE_FILE=docker-compose.yml:docker-compose.prod.yml:docker-compose.proxy.yml
DOMAIN=app.example.com
ACME_EMAIL=you@example.com
PROXY_DATA_DIR=/srv/template-app/caddy     # sudo install -d -m 700 /srv/template-app/caddy
```

Point DNS at the server and open ports 80 and 443; Caddy gets and renews a Let's Encrypt certificate.

**Tailnet-only host** (no public ports): set `DOMAIN` to the machine's `<host>.<tailnet>.ts.net` name, run `tailscale cert <that name>` into a folder, add a `tls.caddy` in the same folder containing `tls /certs/<name>.crt /certs/<name>.key`, and set `TLS_DIR` to that folder. Renew with `tailscale cert` (a monthly cron) and `docker compose restart proxy`.

## 2c. Layout C: home-LAN server

Layout B plus `docker-compose.lan.yml`, with:

```bash
PROXY_BIND_IP=192.168.1.10      # the server's LAN address only, so Docker can't expose it elsewhere
LAN_SITES=192.168.1.10, server.local
LAN_DEFAULT_SNI=192.168.1.10
LAN_HTTP_PORT=80
LAN_HTTPS_PORT=443
```

Devices trust Caddy's internal CA as in [lan-testing.md](lan-testing.md).

## 3. Start, update, check

```bash
cd /opt/stacks/template-app
docker compose up -d --build --wait      # first start, and after every update
git pull && docker compose up -d --build --wait
docker compose ps                        # all healthy?
curl -fsS http://127.0.0.1:8181/healthz  # the API directly
docker compose logs -f --tail=100
```

Migrations run when the API starts; a failed migration stops it, and `docker compose logs api` says which. Roll back by checking out the previous tag and restoring the last backup ([backups.md](backups.md)).

## Firewall

Docker writes its own iptables rules, so a port published on `0.0.0.0` skips `ufw`. That's why the base stack binds to `127.0.0.1` and the LAN override binds to `PROXY_BIND_IP`. On a public server allow only SSH (key-only), 80 and 443.
