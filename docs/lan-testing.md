# Testing on a phone over the LAN

Run the app on your Mac and open it from a phone (or any device) on the same Wi-Fi, over HTTPS, with the same proxy config the server uses.

## Start it

```bash
scripts/web.sh --lan
```

The script finds this machine's LAN addresses (its IPv4 addresses and, on a Mac, `<name>.local`), then starts:

```
COMPOSE_FILE=docker-compose.yml:docker-compose.proxy.yml:docker-compose.lan.yml
```

with `LAN_SITES` and `LAN_DEFAULT_SNI` filled in. It prints the addresses to open, such as `https://192.168.1.20:8443` and `https://my-mac.local:8443`.

- Wrong or missing address? Set it yourself: `LAN_HOSTS="192.168.1.20, my-mac.local" scripts/web.sh --lan`.
- Different ports? `LAN_HTTPS_PORT=9443 LAN_HTTP_PORT=9080 scripts/web.sh --lan`.
- Stop it: `COMPOSE_FILE=docker-compose.yml:docker-compose.proxy.yml:docker-compose.lan.yml docker compose down`.
- `scripts/web.sh --docker` brings back the local-only stack.

**Anyone on the network can reach the app while this runs.** Use it on networks you trust, with throwaway data.

## Trust the certificate (once per device)

Caddy issues certificates for IP addresses and `.local` names from its own local certificate authority, which phones don't trust yet. Install its root certificate once; it stays valid as long as the `caddy-data` volume exists.

1. Copy the root certificate out of the proxy:

   ```bash
   COMPOSE_FILE=docker-compose.yml:docker-compose.proxy.yml:docker-compose.lan.yml \
     docker compose cp proxy:/data/caddy/pki/authorities/local/root.crt ./caddy-local-root.crt
   ```

2. **iPhone / iPad:** AirDrop or email `caddy-local-root.crt` to the device and open it. Then:
   - Settings → General → VPN & Device Management → the downloaded profile → Install.
   - Settings → General → About → Certificate Trust Settings → turn on full trust for "Caddy Local Authority".
3. **Android:** Settings → Security → Encryption & credentials → Install a certificate → CA certificate.
4. **Mac browsers:** `open caddy-local-root.crt`, add it to the login keychain, and set it to "Always Trust".

Delete `caddy-local-root.crt` afterwards. It isn't secret, but it doesn't belong in the repo (`.gitignore` ignores `*.crt` as a backstop).

If you run `docker compose down -v`, the volume and its CA are deleted and the phone has to trust the new one.

## Native iOS app on a device

Point the app's `Config/Local.xcconfig` at `https:/$()/<your-mac>.local:8443` once the certificate is trusted (`mobile/AGENTS.md`). The simulator can use `http://localhost:8080` with the native API instead.

## Why this design

- The phone gets the same proxy, headers and CSP as production (`deploy/template-app.caddy`), so what you test is what ships.
- HTTPS matters: browser features such as the Wake Lock API, service workers and the clipboard only work on secure origins.
- Phones that connect by IP send no server name (SNI); `DEFAULT_SNI` tells Caddy which certificate to present to them.
