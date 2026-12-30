package core

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// DefaultShutdownTimeout is the default maximum duration to wait for active requests during graceful shutdown.
const DefaultShutdownTimeout = 10 * time.Second

// Shutdown gracefully stops the active HTTP server without interrupting in-flight requests.
// If no server is currently running, Shutdown returns nil.
func (app *Application) Shutdown(ctx context.Context) error {
	app.serverMu.Lock()
	srv := app.server
	app.serverMu.Unlock()

	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}

// RunGraceful starts the HTTP server on addr and listens for OS termination signals
// (SIGINT / SIGTERM), draining active requests within shutdownTimeout (default 10s) before returning nil.
func (app *Application) RunGraceful(addr string, shutdownTimeout ...time.Duration) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := newDefaultHTTPServer(addr, app)
	return app.RunServerGraceful(ctx, srv, shutdownTimeout...)
}

// RunServerGraceful runs srv until ctx is canceled (or ListenAndServe fails), then shuts srv down
// gracefully within shutdownTimeout (default DefaultShutdownTimeout).
func (app *Application) RunServerGraceful(ctx context.Context, srv *http.Server, shutdownTimeout ...time.Duration) error {
	timeout := DefaultShutdownTimeout
	if len(shutdownTimeout) > 0 && shutdownTimeout[0] > 0 {
		timeout = shutdownTimeout[0]
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.RunServer(srv)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		shutdownErr := app.Shutdown(shutdownCtx)
		serveErr := <-errCh
		if shutdownErr != nil {
			return shutdownErr
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return serveErr
		}
		return nil
	}
}

func newDefaultHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}
