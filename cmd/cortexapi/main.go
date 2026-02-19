package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/admin"
	"github.com/kuntardivyang/cortexapi/internal/ai/adaptive"
	"github.com/kuntardivyang/cortexapi/internal/ai/anomaly"
	"github.com/kuntardivyang/cortexapi/internal/ai/autodoc"
	"github.com/kuntardivyang/cortexapi/internal/config"
	"github.com/kuntardivyang/cortexapi/internal/metrics"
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

	// Init AI components
	sampler := autodoc.NewSampler(db, cfg.AI.AutoDocs.SampleRate, cfg.AI.AutoDocs.RedactHeaders, cfg.AI.AutoDocs.RedactBodyFields)
	docGenerator := autodoc.NewGenerator(sampler, db)
	detector := anomaly.NewDetector(db, cfg.AI.AnomalyDetection.Threshold)
	learner := adaptive.NewLearner(db, 7)

	// Register pipeline handlers for traffic sampling and metrics
	pipe.OnLog(func(entry pipeline.LogEntry) {
		// Prometheus metrics
		metrics.RequestsTotal.WithLabelValues(entry.Method, entry.RouteID, strconv.Itoa(entry.StatusCode)).Inc()
		metrics.RequestDuration.WithLabelValues(entry.Method, entry.RouteID).Observe(entry.LatencyMs / 1000.0)

		// Traffic sampling for auto-docs
		if cfg.AI.AutoDocs.Enabled && entry.RouteID != "" && sampler.ShouldSample(entry.RouteID) {
			sampler.StoreSample(autodoc.TrafficSample{
				RouteID:        entry.RouteID,
				Method:         entry.Method,
				ResponseStatus: entry.StatusCode,
			})
		}
	})

	pipe.Start(2)
	defer pipe.Stop()

	// Init proxy
	px := proxy.New(db, pipe)
	if err := px.ReloadRoutes(); err != nil {
		slog.Error("failed to load routes", "error", err)
		os.Exit(1)
	}

	// Init admin API with AI handlers
	docsHandler := admin.NewDocsHandler(docGenerator)
	aiHandlers := admin.NewAIHandlers(detector, learner)
	adm := admin.New(db, px, cfg, docsHandler, aiHandlers)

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

	errCh := make(chan error, 3)

	go func() {
		slog.Info("proxy server starting", "addr", cfg.Proxy.Listen)
		errCh <- proxyServer.ListenAndServe()
	}()

	go func() {
		slog.Info("admin server starting", "addr", cfg.Admin.Listen)
		errCh <- adminServer.ListenAndServe()
	}()

	// Metrics server (separate port)
	if cfg.Metrics.Enabled {
		metricsServer := &http.Server{
			Addr:    cfg.Metrics.Listen,
			Handler: metrics.Handler(),
		}
		go func() {
			slog.Info("metrics server starting", "addr", cfg.Metrics.Listen)
			errCh <- metricsServer.ListenAndServe()
		}()
	}

	slog.Info("CortexAPI ready",
		"proxy", cfg.Proxy.Listen,
		"admin", cfg.Admin.Listen,
		"metrics", cfg.Metrics.Listen,
	)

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
