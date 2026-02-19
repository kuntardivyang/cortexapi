package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/kuntardivyang/cortexapi/internal/config"
	"github.com/kuntardivyang/cortexapi/internal/metrics"
	"github.com/kuntardivyang/cortexapi/internal/proxy"
	"github.com/kuntardivyang/cortexapi/internal/store"
)

type Server struct {
	router *chi.Mux
	store  *store.Store
	proxy  *proxy.Proxy
	cfg    *config.Config
}

func New(s *store.Store, px *proxy.Proxy, cfg *config.Config, docsHandler *DocsHandler, aiHandlers *AIHandlers) *Server {
	srv := &Server{
		store: s,
		proxy: px,
		cfg:   cfg,
	}

	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.SetHeader("Content-Type", "application/json"))

	// Basic auth for admin
	if cfg.Admin.Auth.Username != "" {
		r.Use(chimw.BasicAuth("cortexapi", map[string]string{
			cfg.Admin.Auth.Username: cfg.Admin.Auth.Password,
		}))
	}

	// Routes CRUD
	r.Route("/admin/routes", func(r chi.Router) {
		r.Get("/", srv.listRoutes)
		r.Post("/", srv.createRoute)
		r.Get("/{id}", srv.getRoute)
		r.Put("/{id}", srv.updateRoute)
		r.Delete("/{id}", srv.deleteRoute)
	})

	// Consumers CRUD
	r.Route("/admin/consumers", func(r chi.Router) {
		r.Get("/", srv.listConsumers)
		r.Post("/", srv.createConsumer)
		r.Get("/{id}", srv.getConsumer)
		r.Delete("/{id}", srv.deleteConsumer)
	})

	// Analytics
	r.Route("/admin/analytics", func(r chi.Router) {
		r.Get("/overview", srv.analyticsOverview)
		r.Get("/timeseries", srv.analyticsTimeseries)
	})

	// AI Features — Docs
	if docsHandler != nil {
		r.Get("/admin/docs/openapi", docsHandler.GetOpenAPI)
		r.Get("/admin/docs", docsHandler.GetDocsPage)
		r.Post("/admin/docs/regenerate", docsHandler.Regenerate)
	}

	// AI Features — Anomalies & Adaptive
	if aiHandlers != nil {
		r.Get("/admin/anomalies", aiHandlers.ListAnomalies)
		r.Get("/admin/rate-limits/adaptive", aiHandlers.ListAdaptiveBaselines)
	}

	// System
	r.Get("/admin/health", srv.health)
	r.Put("/admin/config/reload", srv.reloadConfig)

	// Metrics
	r.Handle("/metrics", metrics.Handler())

	srv.router = r
	return srv
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
