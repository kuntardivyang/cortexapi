package proxy

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/kuntardivyang/cortexapi/internal/pipeline"
	"github.com/kuntardivyang/cortexapi/internal/store"
)

type Proxy struct {
	router   *chi.Mux
	store    *store.Store
	pipeline *pipeline.Pipeline
	routes   atomic.Value // []store.Route
}

func New(s *store.Store, p *pipeline.Pipeline) *Proxy {
	px := &Proxy{
		store:    s,
		pipeline: p,
	}

	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(px.requestIDMiddleware)
	r.Use(px.loggingMiddleware)

	r.HandleFunc("/*", px.handleProxy)

	px.router = r
	return px
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.router.ServeHTTP(w, r)
}

// ReloadRoutes loads routes from the store and updates the atomic cache.
func (p *Proxy) ReloadRoutes() error {
	routes, err := p.store.ListRoutes()
	if err != nil {
		return err
	}
	p.routes.Store(routes)
	slog.Info("proxy routes reloaded", "count", len(routes))
	return nil
}

func (p *Proxy) matchRoute(method, path string) *store.Route {
	routesVal := p.routes.Load()
	if routesVal == nil {
		return nil
	}
	routes := routesVal.([]store.Route)

	for i := range routes {
		r := &routes[i]
		if r.Method != "" && !strings.EqualFold(r.Method, method) {
			continue
		}
		if matchPath(r.Path, path) {
			return r
		}
	}
	return nil
}

// matchPath supports exact match and prefix match with path params like /api/users/:id
func matchPath(pattern, path string) bool {
	patParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	if len(patParts) != len(pathParts) {
		return false
	}

	for i, pp := range patParts {
		if strings.HasPrefix(pp, ":") {
			continue // wildcard param
		}
		if !strings.EqualFold(pp, pathParts[i]) {
			return false
		}
	}
	return true
}

func (p *Proxy) handleProxy(w http.ResponseWriter, r *http.Request) {
	route := p.matchRoute(r.Method, r.URL.Path)
	if route == nil {
		http.Error(w, `{"error":"no matching route"}`, http.StatusNotFound)
		return
	}

	upstream, err := url.Parse(route.Upstream)
	if err != nil {
		slog.Error("invalid upstream URL", "upstream", route.Upstream, "error", err)
		http.Error(w, `{"error":"bad gateway"}`, http.StatusBadGateway)
		return
	}

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = upstream.Scheme
			req.URL.Host = upstream.Host
			if route.StripPath {
				req.URL.Path = strings.TrimPrefix(req.URL.Path, strings.TrimSuffix(route.Path, "/:id"))
				if req.URL.Path == "" {
					req.URL.Path = "/"
				}
			}
			req.Host = upstream.Host
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("proxy error", "upstream", route.Upstream, "error", err)
			http.Error(w, `{"error":"upstream unavailable"}`, http.StatusBadGateway)
		},
	}

	proxy.ServeHTTP(w, r)
}

func (p *Proxy) requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-Id")
		if reqID == "" {
			reqID = uuid.New().String()
		}
		w.Header().Set("X-Request-Id", reqID)
		next.ServeHTTP(w, r)
	})
}

func (p *Proxy) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		latency := time.Since(start)
		w.Header().Set("X-Response-Time", latency.String())

		route := p.matchRoute(r.Method, r.URL.Path)
		routeID := ""
		if route != nil {
			routeID = route.ID
		}

		p.pipeline.Push(pipeline.LogEntry{
			Timestamp:    start,
			RouteID:      routeID,
			Method:       r.Method,
			Path:         r.URL.Path,
			StatusCode:   ww.Status(),
			LatencyMs:    float64(latency.Microseconds()) / 1000.0,
			RequestSize:  int(r.ContentLength),
			ResponseSize: ww.BytesWritten(),
			IP:           r.RemoteAddr,
			UserAgent:    r.UserAgent(),
		})
	})
}
