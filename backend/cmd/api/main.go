// Command api runs the Smoll HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	rand "math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/forhumanz/smoll/backend/internal/config"
	"github.com/forhumanz/smoll/backend/internal/decision"
	"github.com/forhumanz/smoll/backend/internal/httpapi"
	"github.com/forhumanz/smoll/backend/internal/store"
)

const shutdownTimeout = 10 * time.Second

// demoSeed makes the Thompson draws reproducible across runs of the demo.
const demoSeed = 20261128

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	memory := store.NewMemory()
	decisions := decision.NewService(
		decision.DeterministicSource{},
		memory,
		rand.New(rand.NewPCG(demoSeed, 0)),
	)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           httpapi.NewRouter(httpapi.Deps{Decisions: decisions, Store: memory}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down api")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
