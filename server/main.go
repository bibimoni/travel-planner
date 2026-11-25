// Command server is the HarmoTrek Gin API.
//
// main is the composition root: it builds every dependency once and injects it
// through constructors (config → pgx pool → repositories → services → HTTP handlers).
// No package below main constructs its own dependencies.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/bibimoni/travel-planner/server/config"
	"github.com/bibimoni/travel-planner/server/postgres"
	"github.com/bibimoni/travel-planner/server/rest"
	"github.com/bibimoni/travel-planner/server/trip"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tripSvc := trip.NewService(postgres.NewTripRepository(pool))
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: rest.NewRouter(pool, tripSvc)}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
