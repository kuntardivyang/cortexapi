package anomaly

import (
	"math"
	"sort"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

// FeatureVector represents extracted traffic features for one time window.
type FeatureVector struct {
	Timestamp       time.Time `json:"timestamp"`
	RouteID         string    `json:"route_id"`
	RequestCount    float64   `json:"request_count"`
	ErrorRate       float64   `json:"error_rate"`
	LatencyP50      float64   `json:"latency_p50"`
	LatencyP95      float64   `json:"latency_p95"`
	LatencyP99      float64   `json:"latency_p99"`
	AvgRequestSize  float64   `json:"avg_request_size"`
	AvgResponseSize float64   `json:"avg_response_size"`
}

// ToSlice converts the feature vector to a float64 slice for the forest.
func (f *FeatureVector) ToSlice() []float64 {
	return []float64{
		f.RequestCount,
		f.ErrorRate,
		f.LatencyP50,
		f.LatencyP95,
		f.LatencyP99,
		f.AvgRequestSize,
		f.AvgResponseSize,
	}
}

const NumFeatures = 7

// FeatureExtractor extracts per-minute features from request logs.
type FeatureExtractor struct {
	store *store.Store
}

func NewFeatureExtractor(s *store.Store) *FeatureExtractor {
	return &FeatureExtractor{store: s}
}

// ExtractWindow extracts feature vectors for each minute in the given time window.
func (e *FeatureExtractor) ExtractWindow(routeID string, from, to time.Time) ([]FeatureVector, error) {
	rows, err := e.store.DB.Query(`
		SELECT timestamp, method, status_code, latency_ms, request_size, response_size
		FROM request_logs
		WHERE route_id = ? AND timestamp BETWEEN ? AND ?
		ORDER BY timestamp ASC`, routeID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type logEntry struct {
		timestamp    time.Time
		statusCode   int
		latencyMs    float64
		requestSize  int
		responseSize int
	}

	// Group logs by minute
	buckets := make(map[time.Time][]logEntry)
	for rows.Next() {
		var e logEntry
		var method string
		if err := rows.Scan(&e.timestamp, &method, &e.statusCode, &e.latencyMs, &e.requestSize, &e.responseSize); err != nil {
			return nil, err
		}
		minute := e.timestamp.Truncate(time.Minute)
		buckets[minute] = append(buckets[minute], e)
	}

	var features []FeatureVector
	for minute, entries := range buckets {
		fv := FeatureVector{
			Timestamp:    minute,
			RouteID:      routeID,
			RequestCount: float64(len(entries)),
		}

		var errors float64
		var latencies []float64
		var totalReqSize, totalRespSize float64

		for _, e := range entries {
			if e.statusCode >= 400 {
				errors++
			}
			latencies = append(latencies, e.latencyMs)
			totalReqSize += float64(e.requestSize)
			totalRespSize += float64(e.responseSize)
		}

		n := float64(len(entries))
		fv.ErrorRate = errors / n
		fv.AvgRequestSize = totalReqSize / n
		fv.AvgResponseSize = totalRespSize / n

		sort.Float64s(latencies)
		fv.LatencyP50 = percentile(latencies, 0.50)
		fv.LatencyP95 = percentile(latencies, 0.95)
		fv.LatencyP99 = percentile(latencies, 0.99)

		features = append(features, fv)
	}

	// Sort by timestamp
	sort.Slice(features, func(i, j int) bool {
		return features[i].Timestamp.Before(features[j].Timestamp)
	})

	return features, nil
}

// ExtractLatest extracts the feature vector for the most recent minute.
func (e *FeatureExtractor) ExtractLatest(routeID string) (*FeatureVector, error) {
	now := time.Now()
	from := now.Add(-time.Minute).Truncate(time.Minute)
	to := from.Add(time.Minute)

	features, err := e.ExtractWindow(routeID, from, to)
	if err != nil {
		return nil, err
	}
	if len(features) == 0 {
		return nil, nil
	}
	return &features[len(features)-1], nil
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
