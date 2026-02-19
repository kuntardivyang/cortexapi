package admin

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kuntardivyang/cortexapi/internal/store"
)

func (s *Server) listConsumers(w http.ResponseWriter, r *http.Request) {
	consumers, err := s.store.ListConsumers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if consumers == nil {
		consumers = []store.Consumer{}
	}
	json.NewEncoder(w).Encode(consumers)
}

func (s *Server) getConsumer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	consumer, err := s.store.GetConsumer(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if consumer == nil {
		writeError(w, http.StatusNotFound, "consumer not found")
		return
	}
	json.NewEncoder(w).Encode(consumer)
}

func (s *Server) createConsumer(w http.ResponseWriter, r *http.Request) {
	var consumer store.Consumer
	if err := json.NewDecoder(r.Body).Decode(&consumer); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if consumer.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	rawKey, err := s.store.CreateConsumer(&consumer)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      consumer.ID,
		"name":    consumer.Name,
		"api_key": rawKey,
		"message": "Save this API key — it won't be shown again.",
	})
}

func (s *Server) deleteConsumer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteConsumer(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
