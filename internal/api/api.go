package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"hjkl.vn/kindlego/internal/schedule"
)

type Server struct {
	dataDir string
	loc     *time.Location
	log     *slog.Logger
	now     func() time.Time
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /screen.png", s.screen)

	return s.logRequests(mux)
}

func New(dataDir string, loc *time.Location, log *slog.Logger) *Server {
	return &Server{
		dataDir: dataDir,
		loc:     loc,
		log:     log,
		now:     time.Now,
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   s.now().In(s.loc).Format(time.RFC3339),
	})
}

func (s *Server) screen(w http.ResponseWriter, r *http.Request) {
	battery := r.URL.Query().Get("battery")
	if battery != "" {
		s.log.Info("kindle report", "battery", battery)
	}

	filename := schedule.ScreenAt(time.Now(), s.loc)
	http.ServeFile(w, r, filepath.Join(s.dataDir, filename))
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	})
}
