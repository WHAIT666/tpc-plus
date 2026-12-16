// Command api serves the TPC+ HTTP API (api/openapi.yaml).
//
// Configuration comes from the environment, so the same binary runs on a
// laptop and in the container:
//
//	TPCPLUS_ADDR      listen address (default ":8080")
//	TPCPLUS_DATA_DIR  directory for attempts.jsonl and devices.json (default "data")
//
// Devices are paired with `admin pair`, run against the same data directory.
//
// `api healthcheck` asks the running server for /healthz and exits 0 or 1;
// the container image has no shell or curl, so Docker's health check uses it.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the container has no zoneinfo; "today" is Lisbon's

	"github.com/WHAIT666/tpc-plus/backend/internal/attemptlog"
	"github.com/WHAIT666/tpc-plus/backend/internal/calendar"
	"github.com/WHAIT666/tpc-plus/backend/internal/devices"
	"github.com/WHAIT666/tpc-plus/backend/internal/engine/exact"
	"github.com/WHAIT666/tpc-plus/backend/internal/httpapi"
	"github.com/WHAIT666/tpc-plus/backend/internal/release"
	"github.com/WHAIT666/tpc-plus/backend/internal/tutor"
	"github.com/WHAIT666/tpc-plus/backend/internal/voice"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := healthcheck(os.Getenv); err != nil {
			logger.Error("unhealthy", "err", err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Getenv, logger)
	stop()
	if err != nil {
		logger.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, logger *slog.Logger) (err error) {
	addr := envOr(getenv, "TPCPLUS_ADDR", ":8080")
	dataDir := envOr(getenv, "TPCPLUS_DATA_DIR", "data")

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("data dir: %w", err)
	}
	log, err := attemptlog.Open(filepath.Join(dataDir, "attempts.jsonl"))
	if err != nil {
		return err
	}
	defer func() {
		if cerr := log.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close attempt log: %w", cerr)
		}
	}()
	if n := log.Skipped(); n > 0 {
		logger.Warn("attempt log has unreadable lines", "skipped", n)
	}

	tests, err := calendar.Open(filepath.Join(dataDir, "tests.json"))
	if err != nil {
		return err
	}
	// Her days decide when a test is near (ADR-024).
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		return err
	}

	recordings := voice.NewStore(filepath.Join(dataDir, "voice"))
	if missing := recordings.Missing(voice.Recorded()); len(missing) > 0 {
		logger.Warn("recordings missing: some texts cannot be listened to", "missing", len(missing), "first", missing[0])
	}
	asker := tutor.New(tutor.NewStore(dataDir), tutor.Claude{}, tutor.ElevenLabs{}, time.Now, lisbon)
	if _, err := asker.Forget(); err != nil {
		return err
	}
	releases, err := release.Open(filepath.Join(dataDir, "release.json"))
	if err != nil {
		return err
	}

	devs, err := devices.Open(filepath.Join(dataDir, "devices.json"), nil)
	if err != nil {
		return err
	}

	reg, err := exact.Default()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewServer(reg, log, devs, httpapi.WithLogger(logger), httpapi.WithCalendar(tests, lisbon), httpapi.WithReleases(releases), httpapi.WithVoice(recordings), httpapi.WithTutor(asker)).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}

	errc := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", addr, "data_dir", dataDir)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// healthcheck calls GET /healthz on the local server.
func healthcheck(getenv func(string) string) error {
	addr := envOr(getenv, "TPCPLUS_ADDR", ":8080")
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz: %s", resp.Status)
	}
	return nil
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}
