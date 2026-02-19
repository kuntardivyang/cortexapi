package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/admin"
	"github.com/kuntardivyang/cortexapi/internal/config"
	"github.com/kuntardivyang/cortexapi/internal/pipeline"
	"github.com/kuntardivyang/cortexapi/internal/proxy"
	"github.com/kuntardivyang/cortexapi/internal/store"
)

func main() {
	configPath := flag.String("config", "cortexapi.yaml", "path to config file")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Setup logger
	var handler slog.Handler
	if cfg.Logging.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLogLevel(cfg.Logging.Level)})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parseLogLevel(cfg.Logging.Level)})
	}
	slog.SetDefault(slog.New(handler))

	// Init SQLite store
	db, err := store.New(cfg.Database.DSN)
	if err != nil {
		slog.Error("failed to init database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Init Redis (optional)
	redis, err := store.NewRedis(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		slog.Warn("redis not available, rate limiting disabled", "error", err)
		redis = nil
	}
	if redis != nil {
		defer redis.Close()
	}

	// Init log pipeline
	pipe := pipeline.New(db, 10000)
	pipe.Start(2)
	defer pipe.Stop()

	// Init proxy
	px := proxy.New(db, pipe)
	if err := px.ReloadRoutes(); err != nil {
		slog.Error("failed to load routes", "error", err)
		os.Exit(1)
	}

	// Init admin API
	adm := admin.New(db, px, cfg)

	// Start servers
	proxyServer := &http.Server{
		Addr:         cfg.Proxy.Listen,
		Handler:      px,
		ReadTimeout:  cfg.Proxy.ReadTimeout,
		WriteTimeout: cfg.Proxy.WriteTimeout,
	}
	adminServer := &http.Server{
		Addr:    cfg.Admin.Listen,
		Handler: adm,
	}

	errCh := make(chan error, 2)

	go func() {
		slog.Info("proxy server starting", "addr", cfg.Proxy.Listen)
		errCh <- proxyServer.ListenAndServe()
	}()

	go func() {
		slog.Info("admin server starting", "addr", cfg.Admin.Listen)
		errCh <- adminServer.ListenAndServe()
	}()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		slog.Info("shutting down", "signal", sig)
	case err := <-errCh:
		slog.Error("server error", "error", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	proxyServer.Shutdown(ctx)
	adminServer.Shutdown(ctx)
	slog.Info("CortexAPI stopped")
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
