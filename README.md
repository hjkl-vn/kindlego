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
uid 65532. It needs the time zone and CA certificates it embeds, and nothing else.

1. Copy the libraries to the Pi, e.g. `/srv/kindlego/data/`, and let the
   container's user write there:

   ```sh
   sudo chown -R 65532:65532 /srv/kindlego/data
   ```

2. Build and start, binding to the Pi's LAN address only. Docker's published
   ports bypass ufw, so the bind address is what keeps the service private;
   compose refuses to start without `LAN_IP`.

   ```sh
   cd /srv/kindlego        # this repository, with data/ next to docker-compose.yaml
   LAN_IP=192.168.1.20 docker compose up -d --build
   ```

   To build on a laptop instead and copy the image over:

   ```sh
   docker buildx build --platform linux/arm64 -t kindlego:latest --load .
   docker save kindlego:latest | ssh pi docker load
   ```

3. Check it from a phone or laptop on the LAN:

   - `http://192.168.1.20:8080/health`: build date, frame count, last battery report
   - `http://192.168.1.20:8080/preview`: every frame of today
   - `curl -X POST http://192.168.1.20:8080/rebuild`: rebuild today now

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
