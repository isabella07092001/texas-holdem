// Command server startet das Texas-Hold'em-Equity-Backend (Version 2: Bewertung mit 2D-Array).
//
//	go run ./cmd/server -addr :8080
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"texasholdem/internal/api"
	"texasholdem/internal/equity"
	"texasholdem/internal/poker"
)

func main() {
	defaultAddr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		defaultAddr = ":" + port
	}
	addr := flag.String("addr", defaultAddr, "listen address")
	timeout := flag.Duration("timeout", 15*time.Second, "max calculation time per request")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	evaluator := poker.NewEvaluator()
	engine := equity.NewEngine(evaluator, equity.DefaultEngineConfig())
	server := api.NewServer(engine, *timeout, logger)

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      *timeout + 5*time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("listening", "addr", *addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}
