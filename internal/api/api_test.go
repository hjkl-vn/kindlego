package api

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "problem.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "solution.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	for i := 0; i <= 65; i++ {
		err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("replay_%02d.png", i)), []byte("png"), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(dir, time.UTC, log).Routes()
}

func TestRoutes(t *testing.T) {
	h := newTestServer(t)
	cases := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", http.StatusOK},
		{"GET", "/screen.png?battery=73", http.StatusOK},
		{"POST", "/screen.png", http.StatusMethodNotAllowed},
		{"GET", "/nope", http.StatusNotFound},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, rec.Code, c.want)
		}
	}
}
