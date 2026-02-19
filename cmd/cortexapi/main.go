package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/kuntardivyang/cortexapi/internal/config"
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
	logger := slog.New(handler)
	slog.SetDefault(logger)

	// Init SQLite store
	db, err := store.New(cfg.Database.DSN)
	if err != nil {
		slog.Error("failed to init database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Init Redis
	redis, err := store.NewRedis(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		slog.Warn("redis not available, rate limiting disabled", "error", err)
		redis = nil
	}
	if redis != nil {
		defer redis.Close()
	}

	slog.Info("CortexAPI starting",
		"proxy", cfg.Proxy.Listen,
		"admin", cfg.Admin.Listen,
		"metrics", cfg.Metrics.Listen,
	)

	_ = db
	_ = redis
	_ = cfg

	// TODO: Wire proxy, admin, and pipeline servers
	slog.Info("CortexAPI ready")
	select {}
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
