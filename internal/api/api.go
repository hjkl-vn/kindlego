package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"hjkl.vn/kindlego/internal/daily"
	"hjkl.vn/kindlego/internal/render"
	"hjkl.vn/kindlego/internal/schedule"
)

const lowBatteryPercent = 15

// Rebuilder builds a day and makes it live; daily.Builder implements it.
type Rebuilder interface {
	Build(date time.Time) (daily.Manifest, error)
}

type batteryReport struct {
	Percent      int       `json:"percent"`
	AwakeSeconds *int      `json:"awake_seconds,omitempty"`
	At           time.Time `json:"at"`
}

type Server struct {
	dataDir   string
	loc       *time.Location
	log       *slog.Logger
	now       func() time.Time
	rebuilder Rebuilder

	reportMutex sync.Mutex
	lastReport  *batteryReport

	chargeScreenOnce sync.Once
	chargeScreen     []byte
	chargeScreenHash string
}

func New(dataDir string, loc *time.Location, log *slog.Logger, rebuilder Rebuilder) *Server {
	return &Server{
		dataDir:   dataDir,
		loc:       loc,
		log:       log,
		now:       time.Now,
		rebuilder: rebuilder,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /screen.png", s.screen)
	mux.HandleFunc("GET /frames/{name}", s.frame)
	mux.HandleFunc("GET /preview", s.preview)
	mux.HandleFunc("POST /rebuild", s.rebuild)

	return s.logRequests(mux)
}

var (
	errNoLiveDay   = errors.New("no day built yet")
	errDayChanging = errors.New("live day changed while reading it")
)

// liveDay resolves days/current once, so the manifest and the files served
// with it always come from the same day even while a build swaps the link.
// A build deletes the old folder right after the swap, so a manifest that
// vanished between resolving and reading sends it round again.
func (s *Server) liveDay() (dayDir string, manifest daily.Manifest, err error) {
	const resolveAttempts = 3
	daysDir := filepath.Join(s.dataDir, "days")
	for range resolveAttempts {
		target, err := os.Readlink(filepath.Join(daysDir, daily.CurrentLink))
		if errors.Is(err, os.ErrNotExist) {
			return "", daily.Manifest{}, errNoLiveDay
		}
		if err != nil {
			return "", daily.Manifest{}, err
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(daysDir, target)
		}
		manifest, err = daily.ReadManifest(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return target, manifest, err
	}
	return "", daily.Manifest{}, errDayChanging
}

func (s *Server) screen(w http.ResponseWriter, r *http.Request) {
	if report, ok := s.recordReport(r); ok && report.Percent < lowBatteryPercent {
		s.serveChargeScreen(w, r)
		return
	}
	s.serveFrame(w, r, schedule.ScreenAt(s.now(), s.loc))
}

func (s *Server) frame(w http.ResponseWriter, r *http.Request) {
	s.serveFrame(w, r, r.PathValue("name"))
}

// serveFrame sends a file of the live day with its manifest hash as ETag,
// so http.ServeContent answers 304 when the Kindle already shows it.
func (s *Server) serveFrame(w http.ResponseWriter, r *http.Request, name string) {
	// A build may delete the folder between resolving and opening; one
	// retry picks up the new day.
	for attempt := 0; attempt < 2; attempt++ {
		dayDir, manifest, err := s.liveDay()
		if errors.Is(err, errNoLiveDay) {
			http.Error(w, "no day built yet", http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, errDayChanging) {
			break
		}
		if err != nil {
			s.log.Error("reading live day", "err", err)
			http.Error(w, "live day unreadable", http.StatusInternalServerError)
			return
		}

		hash, ok := manifest.Files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		file, err := os.Open(filepath.Join(dayDir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			s.log.Error("opening frame", "name", name, "err", err)
			http.Error(w, "frame unreadable", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		// /screen.png changes content under one URL every 10 minutes, so a
		// Last-Modified would let If-Modified-Since answer 304 for a new frame.
		w.Header().Set("ETag", `"`+hash+`"`)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, name, time.Time{}, file)
		return
	}
	http.Error(w, "live day changed while serving", http.StatusServiceUnavailable)
}

func (s *Server) serveChargeScreen(w http.ResponseWriter, r *http.Request) {
	s.chargeScreenOnce.Do(func() {
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, render.DrawChargeScreen()); err != nil {
			s.log.Error("encoding charge screen", "err", err)
			return
		}
		sum := sha256.Sum256(encoded.Bytes())
		s.chargeScreen = encoded.Bytes()
		s.chargeScreenHash = hex.EncodeToString(sum[:])
	})
	if s.chargeScreen == nil {
		http.Error(w, "charge screen unavailable", http.StatusInternalServerError)
		return
	}

	w.Header().Set("ETag", `"`+s.chargeScreenHash+`"`)
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "charge.png", time.Time{}, bytes.NewReader(s.chargeScreen))
}

// recordReport logs the battery and awake time the Kindle sends with each
// fetch and keeps the latest for /health.
func (s *Server) recordReport(r *http.Request) (batteryReport, bool) {
	query := r.URL.Query()
	percent, err := strconv.Atoi(query.Get("battery"))
	if err != nil {
		return batteryReport{}, false
	}

	report := batteryReport{Percent: percent, At: s.now()}
	if awakeSeconds, err := strconv.Atoi(query.Get("awake")); err == nil {
		report.AwakeSeconds = &awakeSeconds
	}
	s.log.Info("kindle report", "battery", percent, "awake", query.Get("awake"))

	s.reportMutex.Lock()
	s.lastReport = &report
	s.reportMutex.Unlock()
	return report, true
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	type dayStatus struct {
		Date    string    `json:"date"`
		BuiltAt time.Time `json:"built_at"`
		Frames  int       `json:"frames"`
		Game    string    `json:"game"`
	}
	response := struct {
		Status     string         `json:"status"`
		Time       string         `json:"time"`
		Screen     string         `json:"screen"`
		Day        *dayStatus     `json:"day,omitempty"`
		DayError   string         `json:"day_error,omitempty"`
		LastReport *batteryReport `json:"last_report,omitempty"`
	}{
		Status: "ok",
		Time:   s.now().In(s.loc).Format(time.RFC3339),
		Screen: schedule.ScreenAt(s.now(), s.loc),
	}

	_, manifest, err := s.liveDay()
	switch {
	case err != nil:
		response.Status = "no_day"
		response.DayError = err.Error()
	default:
		response.Day = &dayStatus{
			Date:    manifest.Date,
			BuiltAt: manifest.BuiltAt,
			Frames:  len(manifest.Files),
			Game:    fmt.Sprintf("%s vs %s (%s)", manifest.Game.Black, manifest.Game.White, manifest.Game.ID),
		}
		if manifest.Date != s.now().In(s.loc).Format(time.DateOnly) {
			response.Status = "stale"
		}
	}

	s.reportMutex.Lock()
	response.LastReport = s.lastReport
	s.reportMutex.Unlock()

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) rebuild(w http.ResponseWriter, r *http.Request) {
	manifest, err := s.rebuilder.Build(s.now().In(s.loc))
	if err != nil {
		s.log.Error("manual rebuild failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date":     manifest.Date,
		"built_at": manifest.BuiltAt,
		"frames":   len(manifest.Files),
		"game":     manifest.Game.ID,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.log.Info("request", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "took", time.Since(start))
	})
}
