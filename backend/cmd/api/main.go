// Command api runs the calculator REST API.
//
// It listens on PORT (default 8080) and shuts down gracefully on SIGINT or
// SIGTERM, letting in-flight requests finish for up to 10 seconds.
//
// "api healthcheck" instead checks a running server: it requests /healthz on
// 127.0.0.1:PORT and exits 0 if the answer is 200, 1 otherwise. The container
// image has no shell or HTTP client, so its HEALTHCHECK runs this.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BernardoGR/fullstack-calculator/backend/internal/calc"
	"github.com/BernardoGR/fullstack-calculator/backend/internal/httpapi"
)

const (
	shutdownTimeout    = 10 * time.Second
	healthcheckTimeout = 2 * time.Second
)

func main() {
	port := envOr("PORT", "8080")
	switch {
	case len(os.Args) == 2 && os.Args[1] == "healthcheck":
		os.Exit(runHealthcheck(port))
	case len(os.Args) > 1:
		fmt.Fprintln(os.Stderr, "usage: api [healthcheck]")
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// After the first signal, restore default handling so a second one
	// kills the process instead of waiting for the drain.
	context.AfterFunc(ctx, stop)

	addr := ":" + port
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("listen failed", "addr", addr, "err", err)
		os.Exit(1)
	}
	if err := run(ctx, ln, logger); err != nil {
		logger.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

// run serves the API on ln until ctx is cancelled, then shuts down
// gracefully.
func run(ctx context.Context, ln net.Listener, logger *slog.Logger) error {
	srv := &http.Server{
		Handler:           httpapi.NewHandler(calc.New(), logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", ln.Addr().String())
		serveErr <- srv.Serve(ln)
	}()

	select {
	case err := <-serveErr:
		// Serve only returns early on a listener failure.
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

// runHealthcheck probes the server on this host's port and returns the
// process exit code.
func runHealthcheck(port string) int {
	ctx, cancel := context.WithTimeout(context.Background(), healthcheckTimeout)
	defer cancel()
	if err := healthcheck(ctx, "http://127.0.0.1:"+port+"/healthz"); err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	return 0
}

// healthcheck returns nil if a GET of url answers 200 before ctx ends.
func healthcheck(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
