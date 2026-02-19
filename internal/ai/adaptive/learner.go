package adaptive

import (
	"log/slog"
	"math"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

// Baseline represents learned traffic patterns for a consumer.
type Baseline struct {
	ConsumerID   string    `json:"consumer_id"`
	RouteID      string    `json:"route_id,omitempty"`
	WindowStart  time.Time `json:"window_start"`
	RequestCount int       `json:"request_count"`
	AvgLatency   float64   `json:"avg_latency"`
	ErrorRate    float64   `json:"error_rate"`
	StddevCount  float64   `json:"stddev_count"`
}

// Learner computes and stores adaptive baselines from traffic data.
type Learner struct {
	store      *store.Store
	windowDays int
}

func NewLearner(s *store.Store, windowDays int) *Learner {
	if windowDays <= 0 {
		windowDays = 7
	}
	return &Learner{
		store:      s,
		windowDays: windowDays,
	}
}

// Learn computes the baseline for a consumer over the learning window.
func (l *Learner) Learn(consumerID string) error {
	to := time.Now()
	from := to.AddDate(0, 0, -l.windowDays)

	rows, err := l.store.DB.Query(`
		SELECT
			datetime((strftime('%s', timestamp) / 60) * 60, 'unixepoch') as minute,
			COUNT(*) as req_count,
			AVG(latency_ms) as avg_latency,
			AVG(CASE WHEN status_code >= 400 THEN 1.0 ELSE 0.0 END) as error_rate
		FROM request_logs
		WHERE consumer_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY minute
		ORDER BY minute ASC`, consumerID, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()

	var counts []float64
	var latencies []float64
	var errorRates []float64

	for rows.Next() {
		var minute string
		var count int
		var avgLat, errRate float64
		if err := rows.Scan(&minute, &count, &avgLat, &errRate); err != nil {
			return err
		}
		counts = append(counts, float64(count))
		latencies = append(latencies, avgLat)
		errorRates = append(errorRates, errRate)
	}

	if len(counts) == 0 {
		slog.Debug("no data for consumer baseline", "consumer", consumerID)
		return nil
	}

	meanCount, stdCount := meanStd(counts)
	meanLatency, _ := meanStd(latencies)
	meanError, _ := meanStd(errorRates)

	// Store baseline
	_, err = l.store.DB.Exec(`
		INSERT OR REPLACE INTO adaptive_baselines (consumer_id, route_id, window_start, request_count, avg_latency, error_rate, stddev_count)
		VALUES (?, '', ?, ?, ?, ?, ?)`,
		consumerID, from, int(meanCount), meanLatency, meanError, stdCount)
	if err != nil {
		return err
	}

	slog.Info("baseline learned",
		"consumer", consumerID,
		"mean_rpm", int(meanCount),
		"std_rpm", int(stdCount),
		"samples", len(counts),
	)
	return nil
}

// GetBaseline retrieves the stored baseline for a consumer.
func (l *Learner) GetBaseline(consumerID string) (*Baseline, error) {
	var b Baseline
	err := l.store.DB.QueryRow(`
		SELECT consumer_id, route_id, window_start, request_count, avg_latency, error_rate, stddev_count
		FROM adaptive_baselines
		WHERE consumer_id = ? AND route_id = ''
		ORDER BY window_start DESC LIMIT 1`, consumerID).
		Scan(&b.ConsumerID, &b.RouteID, &b.WindowStart, &b.RequestCount, &b.AvgLatency, &b.ErrorRate, &b.StddevCount)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// ListBaselines returns all consumer baselines.
func (l *Learner) ListBaselines() ([]Baseline, error) {
	rows, err := l.store.DB.Query(`
		SELECT consumer_id, route_id, window_start, request_count, avg_latency, error_rate, stddev_count
		FROM adaptive_baselines
		WHERE route_id = ''
		ORDER BY consumer_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var baselines []Baseline
	for rows.Next() {
		var b Baseline
		if err := rows.Scan(&b.ConsumerID, &b.RouteID, &b.WindowStart, &b.RequestCount, &b.AvgLatency, &b.ErrorRate, &b.StddevCount); err != nil {
			return nil, err
		}
		baselines = append(baselines, b)
	}
	return baselines, nil
}

func meanStd(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	n := float64(len(vals))
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean := sum / n

	var variance float64
	for _, v := range vals {
		variance += (v - mean) * (v - mean)
	}
	std := math.Sqrt(variance / n)
	return mean, std
}
