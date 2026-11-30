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

## Deploy on the Pi

The image is a static binary in `scratch` (about 5 MB for arm64), running as
uid 65532. It embeds the time zone data and CA certificates and holds no content:
the problem and game libraries are kept out of Git (`data/.gitignore`) and out of
the image (`.dockerignore`), and reach the container only through the `data/`
volume mount. Copy them to the Pi yourself.

The steps below use `/srv/kindlego` on the Pi and `pi` as its SSH host.

1. Put the code on the Pi. Either clone this repository there, or, if you build
   the image elsewhere (step 3), copy just the compose file:

   ```sh
   ssh pi 'sudo mkdir -p /srv/kindlego/data && sudo chown "$USER" /srv/kindlego'
   scp docker-compose.yaml pi:/srv/kindlego/
   ```

2. Copy the libraries into `/srv/kindlego/data/`, then let the container's user
   write there (it creates `days/` and `shown_games.json`):

   ```sh
   rsync -a data/tsumego data/pro_games pi:/srv/kindlego/data/
   ssh pi 'sudo chown -R 65532:65532 /srv/kindlego/data'
   ```

   `scp -r data/tsumego data/pro_games pi:/srv/kindlego/data/` works too, but
   rsync copies only what changed when you update a library later. Copy the two
   library folders by name: syncing the whole `data/` folder, especially with
   `--delete`, would overwrite or remove the Pi's `days/` and `shown_games.json`.
   After updating a library, run the `chown` again and `POST /rebuild` (step 4)
   if today's content should change.

3. Build and start, binding to the Pi's LAN address only. Docker's published
   ports bypass ufw, so the bind address is what keeps the service private;
   compose refuses to start without `LAN_IP`.

   Set `LAN_IP` once in `/srv/kindlego/.env` (gitignored; compose reads it):

   ```sh
   echo 'LAN_IP=192.168.1.20' > /srv/kindlego/.env
   ```

   Then, on the Pi from a clone of this repository:

   ```sh
   cd /srv/kindlego
   docker compose up -d --build
   ```

   Or build on a laptop and copy the image over, then start it on the Pi without
   `--build` (compose uses the loaded `kindlego:latest`):

   ```sh
   docker buildx build --platform linux/arm64 -t kindlego:latest --load .
   docker save kindlego:latest | ssh pi docker load
   ssh pi 'cd /srv/kindlego && docker compose up -d'
   ```

   On first start the server builds today right away (about 10 s on a laptop,
   longer on the Pi); `docker compose logs -f` shows `day built` when it is done.

4. Check it from a phone or laptop on the LAN:

   - `http://192.168.1.20:8080/health`: build date, frame count, last battery report
   - `http://192.168.1.20:8080/preview`: every frame of today
   - `curl -X POST http://192.168.1.20:8080/rebuild`: rebuild today now

## Remote access through a Cloudflare tunnel

The Kindle always fetches over the LAN, so the display keeps working without
internet. The tunnel is only for people: `/preview`, `/health` and `/rebuild`
from a phone anywhere, behind Cloudflare Access. `cloudflared` runs as a second
container that dials out to Cloudflare; nothing new is published on the Pi.

1. In the Cloudflare dashboard (Zero Trust → Networks → Tunnels), create a
   tunnel of type Cloudflared and copy its token.
2. Protect the hostname **before** routing it, so it is never public: under
   Zero Trust → Access → Applications, add a self-hosted application for the
   hostname you will use (e.g. `go.example.com`) with a policy that allows only
   your email address.
3. In the tunnel, add a public hostname `go.example.com` with service
   `http://kindlego:8080` (the compose service name, reachable on the compose
   network).
4. On the Pi, put the token next to `docker-compose.yaml` in `.env`, which is
   gitignored, and keep it private: anyone with it can run your tunnel.

   ```sh
   # /srv/kindlego/.env
   LAN_IP=192.168.1.20
   TUNNEL_TOKEN=eyJh...
   ```

5. Start both containers; the tunnel is behind a compose profile, so plain
   `docker compose up -d` keeps running the LAN server only:

   ```sh
   docker compose --profile tunnel up -d
   docker compose logs cloudflared    # "Registered tunnel connection" when up
   ```

Open `https://go.example.com/preview`; Cloudflare asks for your email and a
one-time code first. `curl -X POST` to `/rebuild` from outside needs an Access
service token (`CF-Access-Client-Id` / `CF-Access-Client-Secret` headers), so
rebuilding from the phone is easiest from the LAN or by adding a service token
to the Access policy.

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
