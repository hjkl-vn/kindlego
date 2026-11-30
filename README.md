# Display Tsumego and replay Go games with Kindle-dash

A Raspberry Pi renders every screen of the day as a PNG; a jailbroken Kindle
running an adapted kindle-dash fetches `/screen.png` every 10 minutes. The
design is in `docs/Kindle Fridge Go Display — Design Spec.md`.

## Data directory

The server reads and writes one directory (`DATA_DIR`, `/data` in Docker):

```
data/
  tsumego/            problem library (manifest.json, schedule.json, problems/)
  pro_games/          game library (manifest.json, schedule.json, games/)
  days/               built by the server: one folder per day + the `current` link
  shown_games.json    written by the server: OGS games already shown
```

The libraries are prepared offline and copied to the Pi. On start-up the server
builds today right away if `days/current` is missing, from an earlier date, or
missing any screen; after that it builds at 00:05 every day.

## How it is reached

The server listens only on the Pi's loopback address (`127.0.0.1:8080`).
Everything else, the Kindle included, comes in through the Cloudflare tunnel
that already runs on the Pi as a `cloudflared` systemd service: Cloudflare routes
a public hostname (e.g. `go.example.com`) to `http://localhost:8080` behind
Cloudflare Access. The Pi's LAN address never matters, so no DHCP reservation is
needed, and nothing on the Pi is published to the LAN.

Access lets in two kinds of client:

- people, after an email one-time code: `/preview`, `/health`, `/rebuild`;
- the Kindle, with a service token sent as two headers on each fetch.

The display needs the internet: if it is down, the Kindle keeps its last image.

## Deploy on the Pi

The image is a static binary in `scratch` (about 5 MB for arm64), running as
uid 65532. It embeds the time zone data and CA certificates and holds no content:
the problem and game libraries are kept out of Git (`data/.gitignore`) and out of
the image (`.dockerignore`), and reach the container only through the `data/`
volume mount. Copy them to the Pi yourself.

The steps below use `/srv/kindlego` on the Pi, `pi` as its SSH host and
`go.example.com` as the public hostname.

### 1. Cloudflare (dashboard, once)

1. **Tunnel.** Use the tunnel the Pi's `cloudflared` service already runs.
2. **Service token for the Kindle.** Zero Trust → Access → Service credentials:
   create a service token and copy its Client ID and Client Secret (the secret is
   shown once).
3. **Access application, before the route**, so the hostname is never public:
   Access → Applications → add a self-hosted application for `go.example.com`
   with two policies:
   - action *Allow*, include *Emails*: your address (people);
   - action *Service Auth*, include *Service Token*: the token from step 2 (the Kindle).
4. **Route.** Add the public hostname `go.example.com` with service
   `http://localhost:8080` to that tunnel:
   - remotely managed tunnel (token install): Zero Trust → Networks → Tunnels →
     your tunnel → Public Hostname;
   - locally managed tunnel (`/etc/cloudflared/config.yml`): add an ingress rule
     above the final catch-all, then `sudo systemctl restart cloudflared`:

     ```yaml
     ingress:
       - hostname: go.example.com
         service: http://localhost:8080
       # ... existing rules, ending with the catch-all
       - service: http_status:404
     ```
5. **Bot protection.** If Bot Fight Mode is on for the domain (Security → Bots),
   turn it off: it challenges non-browser clients like the Kindle's curl, and on
   the free plan it cannot be skipped for one hostname.

### 2. The Pi

1. Install Docker Engine with the compose plugin, and check the clock is
   synchronised (`timedatectl`): the Pi's clock picks the screen.

2. Put the code there:

   ```sh
   ssh pi 'sudo mkdir -p /srv/kindlego && sudo chown "$USER" /srv/kindlego'
   ssh pi 'git clone https://github.com/hjkl-vn/kindlego.git /srv/kindlego'
   ```

3. Copy the libraries from your laptop and let the container's user write there
   (it creates `days/` and `shown_games.json`):

   ```sh
   rsync -a data/tsumego data/pro_games pi:/srv/kindlego/data/
   ssh pi 'sudo chown -R 65532:65532 /srv/kindlego/data'
   ```

   Copy the two library folders by name: syncing the whole `data/` folder,
   especially with `--delete`, would overwrite or remove the Pi's `days/` and
   `shown_games.json`.

4. Build and start. If something else on the Pi already uses port 8080, change
   the host side of `127.0.0.1:8080:8080` in `docker-compose.yaml` and the
   tunnel's service URL to match.

   ```sh
   cd /srv/kindlego
   docker compose up -d --build       # the first build on the Pi takes a few minutes
   docker compose logs -f             # wait for "day built", then Ctrl-C
   ```

   To build on a laptop instead: `docker buildx build --platform linux/arm64 -t
   kindlego:latest --load .`, then `docker save kindlego:latest | ssh pi docker
   load`, and `docker compose up -d` on the Pi without `--build`.

### 3. Check

- On the Pi: `curl localhost:8080/health` shows `"status":"ok"` and 68 frames.
- From a phone off your Wi-Fi: `https://go.example.com/preview` asks for your
  email and a one-time code, then shows today's frames.
- The Kindle's request, from a laptop:

  ```sh
  curl -sS -o /dev/null -w '%{http_code}\n' \
    -H "CF-Access-Client-Id: $ACCESS_CLIENT_ID" \
    -H "CF-Access-Client-Secret: $ACCESS_CLIENT_SECRET" \
    "https://go.example.com/screen.png?battery=80"
  ```

  `200` means the token works; a `302` or `403` means Access did not accept it.

### Kindle fetch

kindle-dash's fetch becomes the request above, writing the PNG for drawing:

```sh
curl -fsS --max-time 30 \
  -H "CF-Access-Client-Id: $ACCESS_CLIENT_ID" \
  -H "CF-Access-Client-Secret: $ACCESS_CLIENT_SECRET" \
  -o "$DASH_PNG" "https://go.example.com/screen.png?battery=$BATTERY&awake=$AWAKE"
```

First check over SSH that the Kindle's curl does HTTPS at all
(`curl -sSI https://www.cloudflare.com`). If it fails with a certificate error,
copy a current bundle (`https://curl.se/ca/cacert.pem`) to the Kindle and add
`--cacert /mnt/us/dashboard/cacert.pem`.

### Updating

- Code: `cd /srv/kindlego && git pull && docker compose up -d --build`.
- Libraries: the `rsync` and `chown` from step 2.3, then rebuild today if its
  content should change, from the Pi: `curl -X POST localhost:8080/rebuild`.
- Logs: `docker compose logs --tail 100` for the server,
  `journalctl -u cloudflared -n 100` for the tunnel.

## Environment

| Variable | Default | Meaning |
| --- | --- | --- |
| `ADDR` | `:8080` | Listen address inside the container |
| `DATA_DIR` | `./data` (`/data` in Docker) | Libraries, built days, shown games |
| `TZ_NAME` | `Asia/Ho_Chi_Minh` | Zone that decides the schedule and the day |
| `TZ` | `Asia/Ho_Chi_Minh` in Docker | Zone for log timestamps and folder names |

## Development

```sh
go test ./...                                   # all tests (-short skips the full-day build)
go run ./cmd/server                             # serve ./data on :8080
go run ./cmd/sample -out /tmp/screens -date 2026-11-30   # render sample PNGs
```
