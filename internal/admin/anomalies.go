package admin

import (
	"encoding/json"
	"net/http"

	"github.com/kuntardivyang/cortexapi/internal/ai/adaptive"
	"github.com/kuntardivyang/cortexapi/internal/ai/anomaly"
)

type AIHandlers struct {
	detector *anomaly.Detector
	learner  *adaptive.Learner
}

func NewAIHandlers(d *anomaly.Detector, l *adaptive.Learner) *AIHandlers {
	return &AIHandlers{detector: d, learner: l}
}

func (h *AIHandlers) ListAnomalies(w http.ResponseWriter, r *http.Request) {
	from, to := parseTimeRange(r)
	routeID := r.URL.Query().Get("route_id")

	events, err := h.detector.ListEvents(from, to, routeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if events == nil {
		json.NewEncoder(w).Encode([]struct{}{})
		return
	}
	json.NewEncoder(w).Encode(events)
}

func (h *AIHandlers) ListAdaptiveBaselines(w http.ResponseWriter, r *http.Request) {
	baselines, err := h.learner.ListBaselines()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if baselines == nil {
		json.NewEncoder(w).Encode([]struct{}{})
		return
	}
	json.NewEncoder(w).Encode(baselines)
}
