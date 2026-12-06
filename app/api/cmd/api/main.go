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

	"github.com/forhumanz/smoll/app/api/internal/config"
	"github.com/forhumanz/smoll/app/api/internal/decision"
	"github.com/forhumanz/smoll/app/api/internal/httpapi"
	"github.com/forhumanz/smoll/app/api/internal/llm"
	"github.com/forhumanz/smoll/app/api/internal/ratelimit"
	"github.com/forhumanz/smoll/app/api/internal/shortlist"
	"github.com/forhumanz/smoll/app/api/internal/store"
	"github.com/forhumanz/smoll/app/api/internal/weather"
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

// newCompleter returns the LLM client used for shortlists. Without an API key
// it returns nil, so every decision uses the deterministic fallback
// (fallback_reason "llm_disabled") and the API keeps working.
func newCompleter(cfg config.Config) (shortlist.Completer, error) {
	if cfg.LLMAPIKey == "" {
		slog.Warn("HACKATHON_AI_KEY is not set: the LLM is disabled, decisions use the deterministic fallback")
		return nil, nil
	}
	client, err := llm.New(llm.Config{
		BaseURL: cfg.LLMBaseURL,
		APIKey:  cfg.LLMAPIKey,
		Model:   cfg.LLMModel,
		Timeout: cfg.LLMTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("create llm client: %w", err)
	}
	slog.Info("llm enabled", "model", cfg.LLMModel, "timeout", cfg.LLMTimeout)
	return client, nil
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	completer, err := newCompleter(cfg)
	if err != nil {
		return err
	}
	limiter, err := ratelimit.New(cfg.RateLimit)
	if err != nil {
		return fmt.Errorf("create rate limiter: %w", err)
	}
	weatherClient := weather.NewCached(weather.New(nil, ""), 0, 0)
	memory := store.NewMemory()
	decisions := decision.NewService(
		completer,
		memory,
		rand.New(rand.NewPCG(demoSeed, 0)),
	)
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
		Handler: httpapi.NewRouter(httpapi.Deps{
			Decisions:      decisions,
			Store:          memory,
			Weather:        weatherClient,
			DemoMode:       cfg.DemoMode,
			AllowedOrigins: cfg.AllowedOrigins,
			RateLimit:      limiter,
			TrustProxy:     cfg.TrustProxyHeaders,
		}),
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
