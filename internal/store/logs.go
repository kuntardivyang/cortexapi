package store

import (
	"time"
)

type RequestLog struct {
	ID           int64     `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	RouteID      string    `json:"route_id"`
	ConsumerID   string    `json:"consumer_id,omitempty"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	StatusCode   int       `json:"status_code"`
	LatencyMs    float64   `json:"latency_ms"`
	RequestSize  int       `json:"request_size"`
	ResponseSize int       `json:"response_size"`
	IP           string    `json:"ip"`
	UserAgent    string    `json:"user_agent"`
	Error        string    `json:"error,omitempty"`
}

func (s *Store) InsertLog(l *RequestLog) error {
	_, err := s.DB.Exec(`INSERT INTO request_logs (timestamp, route_id, consumer_id, method, path, status_code, latency_ms, request_size, response_size, ip, user_agent, error) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.Timestamp, l.RouteID, l.ConsumerID, l.Method, l.Path, l.StatusCode, l.LatencyMs, l.RequestSize, l.ResponseSize, l.IP, l.UserAgent, l.Error)
	return err
}

type AnalyticsOverview struct {
	TotalRequests int     `json:"total_requests"`
	ErrorRate     float64 `json:"error_rate"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	P95LatencyMs  float64 `json:"p95_latency_ms"`
}

func (s *Store) GetAnalyticsOverview(from, to time.Time) (*AnalyticsOverview, error) {
	var overview AnalyticsOverview
	err := s.DB.QueryRow(`
		SELECT
			COUNT(*) as total,
			COALESCE(AVG(CASE WHEN status_code >= 400 THEN 1.0 ELSE 0.0 END), 0) as error_rate,
			COALESCE(AVG(latency_ms), 0) as avg_latency
		FROM request_logs WHERE timestamp BETWEEN ? AND ?`, from, to).
		Scan(&overview.TotalRequests, &overview.ErrorRate, &overview.AvgLatencyMs)
	if err != nil {
		return nil, err
	}

	// p95 via approximate percentile
	s.DB.QueryRow(`
		SELECT COALESCE(latency_ms, 0) FROM request_logs
		WHERE timestamp BETWEEN ? AND ?
		ORDER BY latency_ms ASC
		LIMIT 1 OFFSET (SELECT CAST(COUNT(*) * 0.95 AS INTEGER) FROM request_logs WHERE timestamp BETWEEN ? AND ?)`,
		from, to, from, to).Scan(&overview.P95LatencyMs)

	return &overview, nil
}

type TimeseriesPoint struct {
	Bucket       time.Time `json:"bucket"`
	RequestCount int       `json:"request_count"`
	ErrorCount   int       `json:"error_count"`
	AvgLatencyMs float64   `json:"avg_latency_ms"`
}

func (s *Store) GetTimeseries(from, to time.Time, bucketMinutes int) ([]TimeseriesPoint, error) {
	rows, err := s.DB.Query(`
		SELECT
			datetime((strftime('%s', timestamp) / (? * 60)) * (? * 60), 'unixepoch') as bucket,
			COUNT(*) as req_count,
			SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END) as err_count,
			AVG(latency_ms) as avg_latency
		FROM request_logs
		WHERE timestamp BETWEEN ? AND ?
		GROUP BY bucket
		ORDER BY bucket ASC`, bucketMinutes, bucketMinutes, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []TimeseriesPoint
	for rows.Next() {
		var p TimeseriesPoint
		if err := rows.Scan(&p.Bucket, &p.RequestCount, &p.ErrorCount, &p.AvgLatencyMs); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, nil
}
