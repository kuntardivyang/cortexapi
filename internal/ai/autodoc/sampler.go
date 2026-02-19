package autodoc

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

type TrafficSample struct {
	RouteID         string `json:"route_id"`
	Method          string `json:"method"`
	RequestHeaders  string `json:"request_headers"`
	RequestBody     string `json:"request_body"`
	ResponseStatus  int    `json:"response_status"`
	ResponseHeaders string `json:"response_headers"`
	ResponseBody    string `json:"response_body"`
}

type Sampler struct {
	store         *store.Store
	sampleRate    int // samples per route per hour
	redactHeaders []string
	redactFields  []string

	mu       sync.Mutex
	counters map[string]int // route_id -> count this hour
	lastHour int
}

func NewSampler(s *store.Store, sampleRate int, redactHeaders, redactFields []string) *Sampler {
	return &Sampler{
		store:         s,
		sampleRate:    sampleRate,
		redactHeaders: redactHeaders,
		redactFields:  redactFields,
		counters:      make(map[string]int),
		lastHour:      time.Now().Hour(),
	}
}

// ShouldSample returns true if we should capture this request for the given route.
func (s *Sampler) ShouldSample(routeID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentHour := time.Now().Hour()
	if currentHour != s.lastHour {
		s.counters = make(map[string]int)
		s.lastHour = currentHour
	}

	count := s.counters[routeID]
	if count >= s.sampleRate {
		return false
	}
	s.counters[routeID] = count + 1
	return true
}

// StoreSample saves a traffic sample to the database.
func (s *Sampler) StoreSample(sample TrafficSample) {
	// Redact sensitive headers
	sample.RequestHeaders = s.redactHeadersJSON(sample.RequestHeaders)
	sample.ResponseHeaders = s.redactHeadersJSON(sample.ResponseHeaders)

	// Redact sensitive body fields
	sample.RequestBody = s.redactBodyFields(sample.RequestBody)
	sample.ResponseBody = s.redactBodyFields(sample.ResponseBody)

	_, err := s.store.DB.Exec(`INSERT INTO traffic_samples (route_id, method, request_headers, request_body, response_status, response_headers, response_body) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sample.RouteID, sample.Method, sample.RequestHeaders, sample.RequestBody, sample.ResponseStatus, sample.ResponseHeaders, sample.ResponseBody)
	if err != nil {
		slog.Error("failed to store traffic sample", "error", err)
	}
}

// GetSamples retrieves recent samples for a route.
func (s *Sampler) GetSamples(routeID string, limit int) ([]TrafficSample, error) {
	rows, err := s.store.DB.Query(`SELECT route_id, method, request_headers, request_body, response_status, response_headers, response_body FROM traffic_samples WHERE route_id = ? ORDER BY captured_at DESC LIMIT ?`, routeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var samples []TrafficSample
	for rows.Next() {
		var sample TrafficSample
		var reqHeaders, reqBody, respHeaders, respBody sql.NullString
		if err := rows.Scan(&sample.RouteID, &sample.Method, &reqHeaders, &reqBody, &sample.ResponseStatus, &respHeaders, &respBody); err != nil {
			return nil, err
		}
		sample.RequestHeaders = reqHeaders.String
		sample.RequestBody = reqBody.String
		sample.ResponseHeaders = respHeaders.String
		sample.ResponseBody = respBody.String
		samples = append(samples, sample)
	}
	return samples, nil
}

func (s *Sampler) redactHeadersJSON(headersJSON string) string {
	if headersJSON == "" {
		return headersJSON
	}
	var headers map[string]string
	if err := json.Unmarshal([]byte(headersJSON), &headers); err != nil {
		return headersJSON
	}
	for _, h := range s.redactHeaders {
		for k := range headers {
			if strings.EqualFold(k, h) {
				headers[k] = "[REDACTED]"
			}
		}
	}
	out, _ := json.Marshal(headers)
	return string(out)
}

func (s *Sampler) redactBodyFields(bodyJSON string) string {
	if bodyJSON == "" {
		return bodyJSON
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(bodyJSON), &body); err != nil {
		return bodyJSON
	}
	s.redactFieldsRecursive(body)
	out, _ := json.Marshal(body)
	return string(out)
}

func (s *Sampler) redactFieldsRecursive(obj map[string]interface{}) {
	for k, v := range obj {
		for _, field := range s.redactFields {
			if strings.EqualFold(k, field) {
				obj[k] = "[REDACTED]"
				break
			}
		}
		if nested, ok := v.(map[string]interface{}); ok {
			s.redactFieldsRecursive(nested)
		}
	}
}
