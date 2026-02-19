package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) analyticsOverview(w http.ResponseWriter, r *http.Request) {
	from, to := parseTimeRange(r)

	overview, err := s.store.GetAnalyticsOverview(from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	json.NewEncoder(w).Encode(overview)
}

func (s *Server) analyticsTimeseries(w http.ResponseWriter, r *http.Request) {
	from, to := parseTimeRange(r)

	bucketStr := r.URL.Query().Get("bucket_minutes")
	bucket := 5
	if bucketStr != "" {
		if b, err := strconv.Atoi(bucketStr); err == nil && b > 0 {
			bucket = b
		}
	}

	points, err := s.store.GetTimeseries(from, to, bucket)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if points == nil {
		json.NewEncoder(w).Encode([]struct{}{})
		return
	}
	json.NewEncoder(w).Encode(points)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"name":   "cortexapi",
	})
}

func (s *Server) reloadConfig(w http.ResponseWriter, r *http.Request) {
	if err := s.proxy.ReloadRoutes(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "reloaded"})
}

func parseTimeRange(r *http.Request) (time.Time, time.Time) {
	now := time.Now()
	from := now.Add(-1 * time.Hour)
	to := now

	if f := r.URL.Query().Get("from"); f != "" {
		if t, err := time.Parse(time.RFC3339, f); err == nil {
			from = t
		}
	}
	if t := r.URL.Query().Get("to"); t != "" {
		if parsed, err := time.Parse(time.RFC3339, t); err == nil {
			to = parsed
		}
	}

	return from, to
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
