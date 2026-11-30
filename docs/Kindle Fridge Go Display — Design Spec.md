# Kindle Fridge Go Display — Design Spec

Nov 26, 2026 · @Thang Do

## Goals and non-goals

An old Kindle on the fridge shows a passive Go display: one or two tsumego problems each morning, their solutions each evening, and a slow game replay in between. It is decorative and glanced at about a dozen times a day, so timing precision does not matter.

**Goals**

- Daily tsumego: 1–2 problems in the morning, solution in the evening.
- Kifu replay through the day, from my own OGS games and pro games, with an irregular pace.
- Screen blank and the device asleep overnight.
- Runs unattended for weeks; content needs no persistence.

**Non-goals**

- Any interaction on the Kindle: no touch input, no solving on device, no playing moves. The phone is the interactive Go client.
- An OGS client, or OGS credentials on the Kindle.
- Precise timing, Tailscale.

## Hardware and constraints

The device is a Kindle Paperwhite 3 (7th gen) on firmware 5.16.2.1.1, which stays frozen: no updates, OTA blocked.

| Item | Value | Consequence |
| --- | --- | --- |
| Model | Paperwhite 3, 7th gen, Wi-Fi | Touchscreen and frontlight present but unused |
| Firmware | 5.16.2.1.1 | Top of [LanguageBreak](https://github.com/notmarek/LanguageBreak)'s range; WinterBreak2 also covers it |
| Architecture | Soft-float (hard-float starts at 5.16.3) | Install soft-float builds of every extension |
| Display | 1072 × 1448 px, 300 ppi, \~16 grey levels (approximate, to confirm on device) | Render target size and palette |
| Power | Internal battery, on battery not USB | Wi-Fi time per wake is the battery budget |
| Server | Raspberry Pi 5 at home, reached through a Cloudflare tunnel | Renders everything; the Kindle only draws PNGs |

Known PW3 risk: KUAL can fail with "Application Error" after jailbreak; the reported fix is swapping the PEKI KUAL for the classic KUAL.

## Daily schedule

The Kindle wakes every 10 minutes from 07:00 to 23:00 and sleeps overnight; the Pi decides what each wake shows from its own clock. All times are Asia/Ho\_Chi\_Minh.

| Window | Screen | Changes |
| --- | --- | --- |
| 07:00–10:00 | Today's problem(s) | Once; repeat wakes get the same image and skip the redraw |
| 10:00–21:00 | Replay | 66 frames, one per 10-minute slot |
| 21:00–23:00 | Solution(s) | Once |
| 23:00–07:00 | Blank, frontlight off | Device suspended; no wakes |

- Kindle cron: `*/10 7-22 * * *`. The blank screen appears at the last wake (about 22:50), which is acceptable.
- Cadence lives in one config value on each side (Pi frame count, Kindle cron) and is changed together. A mismatch only repeats or skips frames.
- The Pi builds each day's content at 00:05 that day (and at start-up when the live day is missing or stale).

## Screens and rendering rules

Every screen is a 1072 × 1448 portrait PNG, 8-bit grayscale, no alpha, quantised to 16 grey levels, white board with black lines and no textures. A working prototype (Pillow + sgfmill, Inter font) renders each screen at 34–47 KB.

**Common to all boards**

- Coordinates in A19 format: columns A–T skipping I, rows 1–19 from the bottom.
- Board edges drawn as thick lines; on a cropped board, lines on open sides run half a line past the last line so the crop reads as part of a larger board.
- Anti-aliasing by drawing at 4× and downscaling.
- No last-move ring and no progress bar. The highest number on the board marks the last move.

**Numbering moves (current position)**

- The board always shows the real position after the sequence. Each stone played in the sequence shows its own number.
- A point played more than once in the sequence shows its latest stone; the earlier moves go in a note, e.g. "160, 166 at 171".
- A sequence stone captured and not replaced is noted by its point, e.g. "158 at E4". Passes are noted as "n pass".

**Problem screen (07:00) and solution screen (21:00)**

- Two problems stacked, one per half-screen (724 px). No "Black to play" header: problems are always Black to play, and White-to-play problems have their colours swapped on load.
- Each problem is cropped to the points used by its setup and all its variations, plus one line, snapping to the board edge when within two lines of it.
- A crop taller than it is wide is rotated 90° (a board symmetry), so coordinates stay standard.
- Coordinates on the left and bottom only. Line spacing is capped at 96 px.
- Two problems share the screen at one common line spacing (at least 56 px). The split is not fixed at half: each panel's height follows its problem's rows, and spare height is shared equally. If a crop comes out 16 or more lines wide, it is narrowed to the cluster of stones reachable from the solution moves in steps of at most 2 lines; this separates source boards that hold two book diagrams.
- Caption under each problem: a numbered badge and the source, e.g. "Go Game Guru · Hard 06".
- The solution screen uses the same crop and layout, with the correct line numbered from 1 and "Solution" plus any notes in the caption. Solutions use book style, not the current-position rule: the first stone on each point stays drawn even if captured, because the key move is often a sacrifice; later plays there become notes like "7 at 3".

**Replay frame (10:00–21:00)**

- Header: a stone icon for each player's colour, name in bold, rank in grey, then that player's captures so far in grey (e.g. "● Lee Sedol 9p · 12 captures", counted from the frame's last move, play captures only, not dead stones at scoring); date and komi right-aligned.
- Full 19×19 board at 50 px per line (4.2 mm), coordinates on all four sides, centred horizontally, from y = 262 to 1162.
- Footer: "Moves 76–79 of 180" in bold; notes below it in grey, wrapping onto further lines when needed.
- Frame 0 includes handicap and setup stones (`AB`/`AW`).
- Final frame adds the result, e.g. "Lee Sedol (White) wins by resignation".
- SGF comments are not shown.

**Blank screen (night)**

- Plain white.

## Content sources and selection

All picks come from the date plus a fixed seed, so nothing is stored and a day can be rebuilt exactly.

**Tsumego library (permanent, on the Pi).** Built once offline by `build_library.py` from Go Game Guru (hjkl-vn fork) and the sanderland collections converted to SGF: 10,017 unique 19×19 problems, 9,826 verified. Files are named `<id>.sgf`, where the id is a 12-hex SHA-256 of the problem as displayed (stones inside the crop, Black to play, smallest over the 8 symmetries), so duplicates collide by construction; 3,026 duplicates were removed. Every file is Black to play, rotated wide, with one standard root property set. A `manifest.json` carries title, level, topic, verified flag, crop and all merged sources, and a precomputed `schedule.json` holds the daily pairing (5,081 days, every verified problem exactly once, each day with its line spacing), so the server only looks up today's entry. No network access is needed for tsumego.

| Pool | Source | Filter | Notes |
| --- | --- | --- | --- |
| Tsumego | [hjkl-vn/go-problems](https://github.com/hjkl-vn/go-problems), our fork of Go Game Guru's weekly problems: 420 problems, 140 each of easy, intermediate and hard, CC BY-NC-SA | All three levels mixed; must have a "Correct" branch (skips `heart-go-problem.sgf`) | Licences vary by collection; check before use |
| Own games | OGS REST API, player 1182443: game list filtered nightly, the chosen game's SGF downloaded on demand and deleted with the day folder | 19×19, 150–350 moves | Saturdays and Sundays. Public games need no login. Never stored on the server |
| Pro games | Prepared, permanent library on the Pi: 337 games from Go Magic's AlphaGo (55) and Michael Redmond (195) packs and the Hikaru no Go games (87), built by `build_games.py` with content-hash filenames, a manifest and a weekday schedule. More collections can be added later; a candidate addition is the public-domain [CWI Japanese pro games](https://homepages.cwi.nl/~aeb/go/games/index.html) (90,000+) | 19×19, 150–350 moves | Monday to Friday; also the weekend fallback |

**Selection**

- Tsumego, paired by fit: each problem needs (rows + 1.5) line spacings of height, and two problems share one screen at a common spacing of at least 56 px when their heights sum to (1448 − 200) / 56 ≈ 22.3. Sort by height and pair with two pointers (tallest remaining with shortest that fits), which maximises the number of pairs; problems too wide to reach 56 px get single days. Shuffle the resulting days with a fixed seed. Over the 9,826 verified library problems this gives 5,081 days, 6.6% of them single, about 13.9 years. Day d shows cycle entry d mod length. Replaces the earlier rule, where day d showed `pool[2d mod n]` and `pool[(2d + 1) mod n]`. Sanderland problems stay private (book-derived content), on the Pi or in a private repo, not in the public fork.
- Replay game, Monday to Friday: `games[n mod len]` from the library's `schedule.json`, where n counts weekdays since 1970-01-01, so no game is skipped (337 games last about 15 months). The weekend fallback takes `games[len − 1 − (n mod len)]` from the other end of the list.
- Replay game, Saturday and Sunday: one of my finished OGS games that passes every filter and has never been shown before. If OGS is unreachable or no unshown game qualifies, fall back to the day's pro game; a game is never repeated.
  - Source of candidates: the rating history (`/termination-api/player/1182443/v5-rating-history`), one request listing every rated game with end time, my rating, the opponent's rating, win/loss, `annulled` and result type. Only rated games appear there, which gives "ranked only".
  - Won, not annulled.
  - My rank when the game finished at least 9k: rating ≥ about 1,300 (rank = ln(rating / 525) × 23.15; 21 = 9k, 30 = 1d).
  - Opponent stronger than me when the game finished: their rating above mine in that row.
  - Then, per candidate, `/api/v1/games/<id>`: 19×19, not rengo, opponent not a bot, 150–350 moves.
  - Picking: newest unshown game first. A small `shown_games.json` on the Pi lists the OGS game ids already shown and their dates; no game data is kept. The build walks candidates newest first, fetches details only until one passes, then downloads that game's SGF, normalises it in memory and renders the frames. A game is recorded only after its day goes live, and a rebuild of a date that already has a recorded game shows that game again.
- If a pick fails to parse or fails a filter, take the next index.

**Game standardisation.** Pro games (stored) and OGS games (in memory only) go through the same normaliser:

| Field | Standard form | Example |
| --- | --- | --- |
| Filename / id | 12-hex SHA-256 of board size, handicap setup and move sequence; duplicates across archives collide | `3fa1c09be2d4.sgf` |
| `PB`, `PW` | Player names as displayed, Latin script | `Lee Sedol` |
| `BR`, `WR` | `<n>k`, `<n>d` or `<n>p`; OGS ranks from `historical_ratings` at game time | `9p`, `3d`, `6k` |
| `RE` | `B+R`, `W+R`, `B+T`, `W+F`, `B+3.5`, `Void`; empty if unknown | `W+R` |
| `DT` | ISO date of the game | `2016-03-13` |
| `EV` | Event, or `OGS #<game id>` | `Google DeepMind Challenge Match` |
| `KM`, `HA` | Komi and handicap as numbers | `7.5`, `0` |
| `SO` | Collection the game came from | `OGS` |

## Replay pacing algorithm

The game's N moves are split into 66 random-sized chunks that add up to exactly N, so the pace varies but the game always finishes in the 20:50 frame.

1. Seed a random generator with the date plus the fixed seed.
2. Give every chunk the minimum m = min(3, floor(N / 66)), so a frame never crawls one move at a time once N ≥ 132.
3. Draw 66 weights uniformly from \[0.3, 1.7\], scale them to sum to the N − 66m moves left over, round with the largest-remainder method, and add them to the chunks.
4. Cap each chunk at 2 × ceil(N / 66), moving any excess one move at a time to the nearest chunk with room (the smaller one, then the left one, on a tie).
5. Frame k shows the position after chunks 0…k, with chunk k's moves numbered.

Games under 66 moves are rejected (`ErrTooFewMoves`); data collection already excludes them. The collected games run 138–306 moves (median 206), so chunks are 2–3 moves for the shortest games and 4–6 for the longest. With few moves left over the pace is close to even: a 206-move game is mostly 3s with a few 4s.

The Go implementation is the reference for pacing. The Python prototype's random generator differs, so renderer comparisons feed both sides the same chunk list.

At request time the frame index comes from the Pi's clock alone:

```latex
k = \min\left(65,\ \left\lfloor \frac{t - 10{:}00}{10\ \text{min}} \right\rfloor\right)
```

A late or missed Kindle wake just lands on a later frame; nothing is skipped on the Pi's side.

## Backend on the Pi 5

One Docker container runs two jobs: a nightly builder that renders the whole next day to PNG files, and a Go HTTP server that serves the right file for the current time. Nothing is stored beyond the current day's folder.

&#91;embedded content: system overview · nightly build and daytime fetch\]

**Stack**

- Go, written by hand as a learning project: \`net/http\` for the API; \`image.Gray\` and \`image/png\` for output; fogleman/gg for drawing, with Inter TTF fonts embedded via \`go:embed\`; rooklift/sgf (or a hand-written capture routine) in place of `sgfmill` for SGF parsing. The Python prototype stays as the reference: Go output is compared against its PNGs for a fixed set of positions (the ko frame, the sacrifice solutions, a handicap game).
- Scheduler: a goroutine with a timer in the server process; `POST /rebuild` calls the same build, one at a time.
- No database: a `manifest.json` per day describes the frames.

**Daily build (00:05)**

1. Pick today's problems and replay game (see Content sources).
2. Fetch OGS games; on failure, use the pro pool.
3. Render `problem.png`, `solution.png` and `replay_00.png` … `replay_65.png` on up to 4 workers, and write `manifest.json` with each file's SHA-256, the problem ids, the game's metadata and its chunk sizes.
4. Write everything to `days/<date>_<HHMMSS>.partial/` and rename it to `days/<date>_<HHMMSS>/` (the build time keeps a same-day rebuild from touching the live folder). Then point the `days/current` symlink at it by renaming a new symlink over the old one, so readers see one day or the other, never a mix. Delete every other folder only after the swap.
5. A failed build leaves the live day in place, logs the error and retries every 15 minutes.

A day is 68 PNGs plus the manifest, about 2.8 MB, built in about 10 s on a 12-core laptop.

**Endpoints**

| Method | Path | Returns |
| --- | --- | --- |
| GET | `/screen.png?battery=<pct>&awake=<s>` | The PNG for the current time; `ETag` = file hash; logs battery and time awake |
| GET | `/preview` | HTML page listing today's frames, for checking from a phone |
| GET | `/health` | Build date, frame count, last battery report |
| POST | `/rebuild` | Rebuild today now (manual) |

When `battery` is under 15, the response is a "charge me" screen instead of the scheduled one.

## Client on the Kindle

The client is [kindle-dash](https://github.com/pascalw/kindle-dash), adapted: wake on cron, fetch one PNG, draw it, suspend to RAM. Between wakes the screen keeps the last image at zero power.

**Wake cycle**

1. The real-time clock wakes the device.
2. Wi-Fi reconnects; reachability is checked against a public address.
3. `GET /screen.png?battery=<pct>&awake=<s>`; skip the draw when the `ETag` matches the last image.
4. Draw with a partial refresh, and a full refresh every 4th draw against ghosting.
5. Compute the next wake and suspend.

Expected awake time per wake is about 5–15 seconds (estimate, to measure).

**Configuration ([env.sh](https://github.com/pascalw/kindle-dash/blob/main/src/local/env.sh))**

| Setting | Value |
| --- | --- |
| `REFRESH_SCHEDULE` | `*/10 7-22 * * *` |
| `TIMEZONE` | `Asia/Ho_Chi_Minh` |
| `FULL_DISPLAY_REFRESH_RATE` | `4` |
| `WIFI_TEST_IP` | A public address such as `1.1.1.1` (the Pi's LAN address is not fixed) |
| `SLEEP_SCREEN_INTERVAL` | `3600` (stock); its "sleeping" screen replaced by a plain white image |

**Changes to the stock client**

- Frontlight set to 0 at start-up and left off.
- Stop or suppress the stock Kindle UI so its screensaver never draws over the display.
- On a failed fetch, keep the current image and add a small corner marker instead of drawing an error.
- Report battery percentage and seconds awake in the request.
- A start-on-boot job so the display comes back after a reboot or a flat battery.
- SSH over Wi-Fi (USBNetLite or similar) for deploys, logs and stopping the display; `DISABLE_SYSTEM_SUSPEND=true` while debugging.

kindle-dash was written for the Kindle 4 NT; its behaviour on a PW3 is untested.

## Networking and security

Everything reaches the server through a Cloudflare tunnel; nothing on the Pi listens on the LAN. The router offers no DHCP reservation, so the Pi's LAN address can change, and a public hostname is the only stable address the Kindle can use.

- The Pi's existing `cloudflared` systemd service carries the tunnel; the public hostname routes to `http://localhost:8080`. The server's container publishes its port on the Pi's loopback only, so the tunnel is the only way in from the network.
- Cloudflare Access protects the whole hostname and is set up before the route. Two policies: people allowed by email (one-time code) for `/preview`, `/health` and `/rebuild`; the Kindle allowed by a service token, sent as `CF-Access-Client-Id` and `CF-Access-Client-Secret` headers on each fetch.
- The Kindle fetches over HTTPS. Its firmware may carry an outdated certificate bundle; if its curl rejects Cloudflare's certificate, kindle-dash ships a current `cacert.pem` and passes `--cacert`. Bot Fight Mode stays off for the domain so the Kindle's curl is not challenged.
- The display needs the internet: when it is down, the Kindle keeps its last image and shows the failed-fetch marker.
- One project secret: the Access service token on the Kindle. The tunnel's own credentials belong to the existing `cloudflared` service, outside this project. OGS games are still fetched as public data without a login.
- No Tailscale.

## Build order

The Kindle and Pi tracks run in parallel and meet at the first end-to-end fetch.

**Kindle track**

- [ ] Jailbreak (LanguageBreak, or WinterBreak2 if registered with saved Wi-Fi), hotfix, block OTA
- [ ] KUAL and MRPI (classic KUAL if PEKI fails), SSH over Wi-Fi
- [ ] Draw one test PNG by hand: confirm format, orientation, stock UI stays out of the way
- [ ] Install kindle-dash with the schedule, frontlight off, white sleep screen
- [ ] Battery and awake-time reporting, failed-fetch marker, start-on-boot

**Pi track**

- [ ] Board renderer: SGF position to PNG with coordinates and numbered moves (prototype done)
- [ ] Replay pacing and frame rendering, current-position numbering and notes, final frame
- [ ] Tsumego crop, two-problem layout rule, solution rendering
- [ ] Content pools and seeded selection; OGS fetch with fallback
- [ ] Nightly build with atomic folder swap; Go HTTP endpoints; static arm64 binary in a scratch image, Docker behind a Cloudflare tunnel

**Then**

- [ ] End-to-end for one full day; read battery and awake-time logs

## Open questions

- Replay game mix: alternate own and pro games by day, or weight towards one?
- Does a PW3 on this firmware need the stock UI stopped, and does kindle-dash already do it?
- Real battery life at a 10-minute cadence; whether to stretch the cadence later.
- Exact eips PNG requirements on the PW3 (bit depth, rotation).

## Risks

| Risk | Fallback |
| --- | --- |
| Jailbreak fails or KUAL errors | Switch method; classic KUAL; run scripts via `;log` |
| Battery lasts days, not weeks | Fewer wakes, or USB power with the battery concern accepted |
| Stock UI draws over the display | Stop the framework at start-up |
| OGS API changes or is down | Pro-game pool covers the day |
| `sgfmill` unmaintained or chokes on some SGF | Skip bad files; swap parser |

## Sources

- [LanguageBreak](https://github.com/notmarek/LanguageBreak)
- [kindle-dash](https://github.com/pascalw/kindle-dash) and its [env.sh](https://github.com/pascalw/kindle-dash/blob/main/src/local/env.sh), [tips](https://github.com/pascalw/kindle-dash/blob/main/docs/tipstricks.md)
- [OGS developer resources](https://docs.online-go.com), [OGS scripting tips 2025](https://forums.online-go.com/t/ogs-scripting-tips-2025/58794)
- [Kindle Modding wiki FAQ](https://kindlemodding.org/jailbreaking/Legacy/jailbreak-faq.html)
- [PW3 KUAL Application Error thread](https://www.mobileread.com/forums/showthread.php?p=4598384)
