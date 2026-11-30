# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Go backend for a passive Go (the board game) display on a jailbroken Kindle Paperwhite 3 on the fridge. A Raspberry Pi 5 at home renders every screen as a PNG; the Kindle (running an adapted kindle-dash) wakes every 10 minutes from 07:00 to 23:00, fetches `/screen.png`, draws it, and suspends. The Kindle has no logic beyond that: all scheduling decisions happen on the Pi from its own clock.

The full design lives in `docs/Kindle Fridge Go Display — Design Spec.md`. Read it before implementing rendering, selection, pacing or endpoints; it specifies exact pixel layouts, numbering rules, and algorithms. The project is early: only the HTTP server skeleton exists.

This is a hand-written learning project for the user. Prefer explaining and small, reviewable changes over generating large subsystems unasked.

## Commands

```bash
go build ./...                      # build
go run ./cmd/server                 # run the server (env: ADDR=:8080, DATA_DIR=./data, TZ_NAME=Asia/Ho_Chi_Minh)
go test ./...                       # all tests
go test ./internal/api -run TestX   # single test
go vet ./...
```

Module path is `hjkl.vn/kindlego`; Go 1.26, standard library only so far.

## Architecture

- `cmd/server/main.go`: config from env vars, `log/slog` text logger, `http.Server` with graceful shutdown on SIGINT/SIGTERM.
- `internal/api`: `Server` holds `dataDir`, the display `*time.Location`, and the logger. `main` expects a `Routes() http.Handler` method that wires handlers (`health`, `screen`) and wraps them in `logRequests`.

Planned design (from the spec) that new code should fit into:

- **Two jobs, one process**: a goroutine with a timer builds the day at 00:05 (and at start-up if `days/current` is missing or stale) into `days/<date>/`, then atomically swaps the `days/current` symlink to it; `POST /rebuild` calls the same build, one at a time. The HTTP server only picks which pre-rendered file under `days/current` to serve. No database; a per-day `manifest.json` describes frames and their hashes. A failed build must leave yesterday's folder live.
- **Time decides the screen**: before 10:00 problem, 10:00-21:00 replay frame `k = min(65, floor((t - 10:00) / 10min))`, from 21:00 solution (it stays on the Kindle overnight; there is no blank screen). All times in `Asia/Ho_Chi_Minh` (the `loc` on `Server`); never use the host's local time.
- **Deterministic content**: every pick derives from the date plus a fixed seed, so any day can be rebuilt exactly and nothing beyond `shown_games.json` (OGS ids already shown) is persisted.
- **Endpoints**: `GET /screen.png?battery=&awake=` (ETag = file hash; battery < 15 returns a "charge me" screen), `GET /preview`, `GET /health`, `POST /rebuild`.
- **Output format**: 1072 x 1448 portrait, 8-bit grayscale (`image.Gray`), no alpha, 16 grey levels, drawn at 4x and downscaled for anti-aliasing. Coordinates in A19 format (columns skip I).
- **Planned stack**: `net/http`, `image/png`, fogleman/gg with Inter fonts embedded via `go:embed`, rooklift/sgf (or a hand-written capture routine). A Python prototype (Pillow + sgfmill) is the reference renderer; Go output is compared against its PNGs.
- **Deployment**: static arm64 binary in a scratch image. Everything, the Kindle included, reaches the server through the Pi's existing `cloudflared` systemd service (hostname → `http://localhost:8080`) behind Cloudflare Access (people by email, the Kindle by service token headers, over HTTPS); the container publishes its port on loopback only, because the Pi has no DHCP reservation. The only project secret is the service token on the Kindle (OGS data is fetched publicly).
