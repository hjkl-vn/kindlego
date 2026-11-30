package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hjkl.vn/kindlego/internal/api"
	"hjkl.vn/kindlego/internal/daily"
	"hjkl.vn/kindlego/internal/ogs"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	addr := getenv("ADDR", ":8080")
	dataDir := getenv("DATA_DIR", "./data")
	loc, err := time.LoadLocation(getenv("TZ_NAME", "Asia/Ho_Chi_Minh"))
	if err != nil {
		return err
	}

	builder := daily.NewBuilder(dataDir, log, ogs.NewClient())
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(dataDir, loc, log, builder).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go builder.Run(ctx, loc)

	errs := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr, "data", dataDir)
		errs <- srv.ListenAndServe()
	}()

	select {
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
