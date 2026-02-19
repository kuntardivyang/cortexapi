package anomaly

import (
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"github.com/kuntardivyang/cortexapi/internal/store"
)

// AnomalyType categorizes detected anomalies.
type AnomalyType string

const (
	TrafficSpike   AnomalyType = "traffic_spike"
	ErrorSurge     AnomalyType = "error_surge"
	LatencyAnomaly AnomalyType = "latency_anomaly"
	PatternShift   AnomalyType = "pattern_shift"
)

// AnomalyEvent represents a detected anomaly.
type AnomalyEvent struct {
	Timestamp   time.Time   `json:"timestamp"`
	RouteID     string      `json:"route_id"`
	Type        AnomalyType `json:"anomaly_type"`
	Score       float64     `json:"score"`
	Details     string      `json:"details"`
}

// Detector orchestrates anomaly detection across routes.
type Detector struct {
	store     *store.Store
	extractor *FeatureExtractor
	forest    *IsolationForest
	threshold float64

	// Historical baselines for classification
	baselines map[string]*baseline // route_id -> baseline
}

type baseline struct {
	meanCount   float64
	stdCount    float64
	meanError   float64
	stdError    float64
	meanLatency float64
	stdLatency  float64
}

func NewDetector(s *store.Store, threshold float64) *Detector {
	return &Detector{
		store:     s,
		extractor: NewFeatureExtractor(s),
		forest:    NewIsolationForest(1000, 256),
		threshold: threshold,
		baselines: make(map[string]*baseline),
	}
}

// Train retrains the isolation forest on historical data.
func (d *Detector) Train(routeID string, days int) error {
	to := time.Now()
	from := to.AddDate(0, 0, -days)

	features, err := d.extractor.ExtractWindow(routeID, from, to)
	if err != nil {
		return err
	}

	if len(features) < 100 {
		slog.Warn("insufficient data for training", "route", routeID, "samples", len(features))
		return nil
	}

	// Convert to float64 slices
	data := make([][]float64, len(features))
	for i, f := range features {
		data[i] = f.ToSlice()
	}

	d.forest.Fit(data)

	// Compute baselines for classification
	d.computeBaseline(routeID, features)

	slog.Info("anomaly detector trained", "route", routeID, "samples", len(features))
	return nil
}

// Detect scores the latest feature vector and returns an anomaly event if detected.
func (d *Detector) Detect(routeID string) (*AnomalyEvent, error) {
	fv, err := d.extractor.ExtractLatest(routeID)
	if err != nil {
		return nil, err
	}
	if fv == nil {
		return nil, nil
	}

	score := d.forest.Score(fv.ToSlice())
	if score < d.threshold {
		return nil, nil
	}

	anomalyType := d.classify(routeID, fv)

	details, _ := json.Marshal(map[string]interface{}{
		"features": fv,
		"score":    score,
	})

	event := &AnomalyEvent{
		Timestamp: fv.Timestamp,
		RouteID:   routeID,
		Type:      anomalyType,
		Score:     score,
		Details:   string(details),
	}

	// Store event
	d.storeEvent(event)

	return event, nil
}

// ListEvents returns recent anomaly events.
func (d *Detector) ListEvents(from, to time.Time, routeID string) ([]AnomalyEvent, error) {
	query := `SELECT timestamp, route_id, anomaly_type, score, details FROM anomaly_events WHERE timestamp BETWEEN ? AND ?`
	args := []interface{}{from, to}

	if routeID != "" {
		query += ` AND route_id = ?`
		args = append(args, routeID)
	}
	query += ` ORDER BY timestamp DESC LIMIT 100`

	rows, err := d.store.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []AnomalyEvent
	for rows.Next() {
		var e AnomalyEvent
		if err := rows.Scan(&e.Timestamp, &e.RouteID, &e.Type, &e.Score, &e.Details); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func (d *Detector) classify(routeID string, fv *FeatureVector) AnomalyType {
	bl, ok := d.baselines[routeID]
	if !ok {
		return PatternShift
	}

	deviations := map[AnomalyType]float64{
		TrafficSpike:   deviationScore(fv.RequestCount, bl.meanCount, bl.stdCount),
		ErrorSurge:     deviationScore(fv.ErrorRate, bl.meanError, bl.stdError),
		LatencyAnomaly: deviationScore(fv.LatencyP95, bl.meanLatency, bl.stdLatency),
	}

	maxType := PatternShift
	maxDev := 0.0
	for t, dev := range deviations {
		if dev > maxDev {
			maxDev = dev
			maxType = t
		}
	}

	if maxDev < 2.0 {
		return PatternShift
	}
	return maxType
}

func (d *Detector) computeBaseline(routeID string, features []FeatureVector) {
	bl := &baseline{}
	n := float64(len(features))

	for _, f := range features {
		bl.meanCount += f.RequestCount
		bl.meanError += f.ErrorRate
		bl.meanLatency += f.LatencyP95
	}
	bl.meanCount /= n
	bl.meanError /= n
	bl.meanLatency /= n

	for _, f := range features {
		bl.stdCount += (f.RequestCount - bl.meanCount) * (f.RequestCount - bl.meanCount)
		bl.stdError += (f.ErrorRate - bl.meanError) * (f.ErrorRate - bl.meanError)
		bl.stdLatency += (f.LatencyP95 - bl.meanLatency) * (f.LatencyP95 - bl.meanLatency)
	}
	bl.stdCount = math.Sqrt(bl.stdCount / n)
	bl.stdError = math.Sqrt(bl.stdError / n)
	bl.stdLatency = math.Sqrt(bl.stdLatency / n)

	d.baselines[routeID] = bl
}

func (d *Detector) storeEvent(event *AnomalyEvent) {
	_, err := d.store.DB.Exec(`INSERT INTO anomaly_events (timestamp, route_id, anomaly_type, score, details) VALUES (?, ?, ?, ?, ?)`,
		event.Timestamp, event.RouteID, event.Type, event.Score, event.Details)
	if err != nil {
		slog.Error("failed to store anomaly event", "error", err)
	}
}

func deviationScore(value, mean, std float64) float64 {
	if std == 0 {
		return 0
	}
	return math.Abs(value-mean) / std
}
