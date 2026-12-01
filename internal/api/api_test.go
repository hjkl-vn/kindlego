package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hjkl.vn/kindlego/internal/daily"
	"hjkl.vn/kindlego/internal/render"
)

var saigon = time.FixedZone("ICT", 7*60*60)

type fakeRebuilder struct {
	calls int
	err   error
}

func (f *fakeRebuilder) Build(date time.Time) (daily.Manifest, error) {
	f.calls++
	if f.err != nil {
		return daily.Manifest{}, f.err
	}
	return daily.Manifest{Date: date.Format(time.DateOnly), Files: map[string]string{"problem.png": "x"}}, nil
}

// writeLiveDay creates days/<folder>/ with one small file per screen and a
// manifest whose hash for each file is "hash-<name>", then points
// days/current at it.
func writeLiveDay(t *testing.T, dataDir, date string) {
	t.Helper()
	folder := date + "_000500"
	dayDir := filepath.Join(dataDir, "days", folder)
	if err := os.MkdirAll(dayDir, 0o755); err != nil {
		t.Fatal(err)
	}

	names := []string{"problem.png", "solution.png"}
	for frameIndex := range 66 {
		names = append(names, fmt.Sprintf("replay_%02d.png", frameIndex))
	}
	manifest := daily.Manifest{
		Date:    date,
		BuiltAt: time.Date(2026, 11, 30, 0, 5, 0, 0, saigon),
		Game:    daily.GameInfo{ID: "game1", Black: "Alice", White: "Bob"},
		Files:   map[string]string{},
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dayDir, name), []byte("content of "+name), 0o644); err != nil {
			t.Fatal(err)
		}
		manifest.Files[name] = "hash-" + name
	}
	manifestJSON, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(dayDir, daily.ManifestName), manifestJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(folder, filepath.Join(dataDir, "days", daily.CurrentLink)); err != nil {
		t.Fatal(err)
	}
}

func newTestServer(t *testing.T, withDay bool, now time.Time) (*Server, *fakeRebuilder) {
	t.Helper()
	dataDir := t.TempDir()
	if withDay {
		writeLiveDay(t, dataDir, "2026-11-30")
	}
	rebuilder := &fakeRebuilder{}
	server := New(dataDir, saigon, slog.New(slog.NewTextHandler(io.Discard, nil)), rebuilder)
	server.now = func() time.Time { return now }
	return server, rebuilder
}

func get(t *testing.T, handler http.Handler, method, path string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	for key, values := range header {
		request.Header[key] = values
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestRoutes(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 0, 0, 0, saigon))
	handler := server.Routes()

	tests := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", http.StatusOK},
		{"GET", "/screen.png?battery=73", http.StatusOK},
		{"GET", "/preview", http.StatusOK},
		{"GET", "/frames/replay_05.png", http.StatusOK},
		{"GET", "/frames/manifest.json", http.StatusNotFound},
		{"GET", "/frames/..%2Fsecret", http.StatusNotFound},
		{"POST", "/rebuild", http.StatusOK},
		{"GET", "/rebuild", http.StatusMethodNotAllowed},
		{"POST", "/screen.png", http.StatusMethodNotAllowed},
		{"GET", "/nope", http.StatusNotFound},
	}
	for _, tt := range tests {
		if got := get(t, handler, tt.method, tt.path, nil).Code; got != tt.want {
			t.Errorf("%s %s: got %d, want %d", tt.method, tt.path, got, tt.want)
		}
	}
}

func TestScreenServesScheduledFrame(t *testing.T) {
	tests := []struct {
		name     string
		now      time.Time
		wantFile string
	}{
		{"morning", time.Date(2026, 11, 30, 7, 0, 0, 0, saigon), "problem.png"},
		{"replay", time.Date(2026, 11, 30, 11, 25, 0, 0, saigon), "replay_08.png"},
		{"evening", time.Date(2026, 11, 30, 22, 50, 0, 0, saigon), "solution.png"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newTestServer(t, true, tt.now)
			response := get(t, server.Routes(), "GET", "/screen.png?battery=80&awake=9", nil)

			if response.Code != http.StatusOK {
				t.Fatalf("status %d", response.Code)
			}
			if got, want := response.Body.String(), "content of "+tt.wantFile; got != want {
				t.Errorf("body = %q; want %q", got, want)
			}
			if got, want := response.Header().Get("ETag"), `"hash-`+tt.wantFile+`"`; got != want {
				t.Errorf("ETag = %s; want %s", got, want)
			}
			if got := response.Header().Get("Content-Type"); got != "image/png" {
				t.Errorf("Content-Type = %q", got)
			}
		})
	}
}

func TestScreenNotModified(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	handler := server.Routes()

	matching := get(t, handler, "GET", "/screen.png", http.Header{"If-None-Match": {`"hash-replay_08.png"`}})
	if matching.Code != http.StatusNotModified || matching.Body.Len() != 0 {
		t.Errorf("matching ETag: status %d, %d bytes; want 304, empty", matching.Code, matching.Body.Len())
	}

	stale := get(t, handler, "GET", "/screen.png", http.Header{"If-None-Match": {`"hash-replay_07.png"`}})
	if stale.Code != http.StatusOK {
		t.Errorf("previous frame's ETag: status %d; want 200", stale.Code)
	}
}

func TestScreenIgnoresIfModifiedSince(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	header := http.Header{"If-Modified-Since": {time.Date(2026, 11, 30, 11, 15, 0, 0, saigon).UTC().Format(http.TimeFormat)}}

	response := get(t, server.Routes(), "GET", "/screen.png", header)
	if response.Code != http.StatusOK {
		t.Errorf("If-Modified-Since after the build: status %d; want 200, since the frame changed", response.Code)
	}
	if got := response.Header().Get("Last-Modified"); got != "" {
		t.Errorf("Last-Modified = %q; want none, the ETag alone decides", got)
	}
}

func TestScreenWhileLiveDayIsDeleted(t *testing.T) {
	server, _ := newTestServer(t, false, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	daysDir := filepath.Join(server.dataDir, "days")
	if err := os.MkdirAll(daysDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("2026-11-29_000500", filepath.Join(daysDir, daily.CurrentLink)); err != nil {
		t.Fatal(err)
	}

	if got := get(t, server.Routes(), "GET", "/screen.png", nil).Code; got != http.StatusServiceUnavailable {
		t.Errorf("current points at a deleted folder: status %d; want 503 so the Kindle retries", got)
	}
}

func TestScreenLowBattery(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	handler := server.Routes()

	low := get(t, handler, "GET", "/screen.png?battery=14", nil)
	if low.Code != http.StatusOK {
		t.Fatalf("status %d", low.Code)
	}
	image, err := png.Decode(low.Body)
	if err != nil {
		t.Fatalf("charge screen is not a PNG: %v", err)
	}
	if bounds := image.Bounds(); bounds.Dx() != render.ScreenWidth || bounds.Dy() != render.ScreenHeight {
		t.Errorf("charge screen %v", bounds)
	}
	chargeETag := low.Header().Get("ETag")
	if chargeETag == "" || chargeETag == `"hash-replay_08.png"` {
		t.Errorf("charge screen ETag = %q", chargeETag)
	}

	again := get(t, handler, "GET", "/screen.png?battery=12", http.Header{"If-None-Match": {chargeETag}})
	if again.Code != http.StatusNotModified {
		t.Errorf("repeat low-battery fetch: status %d; want 304", again.Code)
	}

	for _, query := range []string{"?battery=15", "?battery=", ""} {
		if got := get(t, handler, "GET", "/screen.png"+query, nil).Body.String(); got != "content of replay_08.png" {
			t.Errorf("/screen.png%s served %q; want the scheduled frame", query, got)
		}
	}
}

func TestScreenWithoutLiveDay(t *testing.T) {
	server, _ := newTestServer(t, false, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	if got := get(t, server.Routes(), "GET", "/screen.png", nil).Code; got != http.StatusServiceUnavailable {
		t.Errorf("status %d; want 503", got)
	}
}

func TestHealth(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	handler := server.Routes()
	get(t, handler, "GET", "/screen.png?battery=64&awake=11", nil)

	var health struct {
		Status string
		Screen string
		Day    struct {
			Date   string
			Frames int
			Game   string
		}
		LastReport struct {
			Percent      int
			AwakeSeconds int `json:"awake_seconds"`
		} `json:"last_report"`
	}
	if err := json.NewDecoder(get(t, handler, "GET", "/health", nil).Body).Decode(&health); err != nil {
		t.Fatal(err)
	}

	if health.Status != "ok" || health.Screen != "replay_08.png" {
		t.Errorf("status %q screen %q", health.Status, health.Screen)
	}
	if health.Day.Date != "2026-11-30" || health.Day.Frames != 68 || !strings.Contains(health.Day.Game, "Alice vs Bob") {
		t.Errorf("day = %+v", health.Day)
	}
	if health.LastReport.Percent != 64 || health.LastReport.AwakeSeconds != 11 {
		t.Errorf("last report = %+v", health.LastReport)
	}

	server.now = func() time.Time { return time.Date(2026, 12, 1, 8, 0, 0, 0, saigon) }
	json.NewDecoder(get(t, handler, "GET", "/health", nil).Body).Decode(&health)
	if health.Status != "stale" {
		t.Errorf("next day status = %q; want stale", health.Status)
	}
}

func TestRebuild(t *testing.T) {
	server, rebuilder := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	handler := server.Routes()

	if response := get(t, handler, "POST", "/rebuild", nil); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "2026-11-30") {
		t.Errorf("rebuild: %d %s", response.Code, response.Body.String())
	}
	if rebuilder.calls != 1 {
		t.Errorf("Build called %d times; want 1", rebuilder.calls)
	}

	rebuilder.err = errors.New("library missing")
	if response := get(t, handler, "POST", "/rebuild", nil); response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "library missing") {
		t.Errorf("failed rebuild: %d %s", response.Code, response.Body.String())
	}
}

func TestPreview(t *testing.T) {
	server, _ := newTestServer(t, true, time.Date(2026, 11, 30, 11, 25, 0, 0, saigon))
	body := get(t, server.Routes(), "GET", "/preview", nil).Body.String()

	problemAt := strings.Index(body, `src="/frames/problem.png"`)
	firstReplayAt := strings.Index(body, `src="/frames/replay_00.png"`)
	solutionAt := strings.Index(body, `src="/frames/solution.png"`)
	if problemAt < 0 || firstReplayAt < problemAt || solutionAt < firstReplayAt {
		t.Errorf("frames missing or out of order: problem %d, replay_00 %d, solution %d", problemAt, firstReplayAt, solutionAt)
	}
	if !strings.Contains(body, `<figure class="current">
  <a href="/frames/replay_08.png">`) {
		t.Error("current frame replay_08.png not highlighted")
	}
}
