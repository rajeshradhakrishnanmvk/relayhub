// Package main is the entry point for the RelayHub server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/relayhub/relayhub/internal/auth"
	"github.com/relayhub/relayhub/internal/backplane"
	"github.com/relayhub/relayhub/internal/config"
	"github.com/relayhub/relayhub/internal/hub"
	"github.com/relayhub/relayhub/internal/observability"
	"github.com/relayhub/relayhub/internal/session"
	"github.com/relayhub/relayhub/internal/transport"
)

// Version is set at build time via -ldflags.
var Version = "dev"

func main() {
	configPath := flag.String("config", "", "Path to configuration file (YAML)")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize structured logger
	logger := observability.NewLogger(cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(logger)

	slog.Info("starting RelayHub",
		"version", Version,
		"port", cfg.Server.Port,
		"backplane", cfg.Backplane.Type,
	)

	// Initialize metrics
	metrics := observability.NewMetrics()

	// Initialize backplane
	var bp backplane.Backplane
	switch cfg.Backplane.Type {
	case "redis":
		bp, err = backplane.NewRedisBackplane(cfg.Backplane.Redis, metrics)
		if err != nil {
			slog.Error("failed to connect to Redis backplane", "error", err)
			os.Exit(1)
		}
		slog.Info("connected to Redis backplane", "addr", cfg.Backplane.Redis.Addr)
	default:
		bp = backplane.NewLocalBackplane()
		slog.Info("using local backplane (single-instance mode)")
	}
	defer bp.Close()

	// Initialize session registries
	connRegistry := session.NewConnectionRegistry()
	groupRegistry := session.NewGroupRegistry()

	// Initialize hub manager
	hubManager := hub.NewManager(connRegistry, groupRegistry, bp, metrics)

	// Initialize auth middleware
	authenticator := auth.NewAuthenticator(cfg.Auth)

	// Initialize WebSocket handler
	wsHandler := transport.NewWebSocketHandler(
		hubManager,
		connRegistry,
		authenticator,
		metrics,
		cfg.Server,
	)

	// Set up HTTP routes
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler.HandleUpgrade)
	mux.HandleFunc("/healthz", observability.HealthzHandler())
	mux.HandleFunc("/readyz", observability.ReadyzHandler(bp))
	mux.Handle("/metrics", observability.MetricsHandler())

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start server
	go func() {
		slog.Info("server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	slog.Info("shutdown signal received, draining connections...")

	// Shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeoutSec)*time.Second)
	defer cancel()

	// Close all WebSocket connections gracefully
	connRegistry.CloseAll("server shutting down")

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}

	slog.Info("server stopped")
}
