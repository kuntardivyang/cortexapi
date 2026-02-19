package admin

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kuntardivyang/cortexapi/internal/store"
)

func (s *Server) listRoutes(w http.ResponseWriter, r *http.Request) {
	routes, err := s.store.ListRoutes()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if routes == nil {
		routes = []store.Route{}
	}
	json.NewEncoder(w).Encode(routes)
}

func (s *Server) getRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	route, err := s.store.GetRoute(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if route == nil {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	json.NewEncoder(w).Encode(route)
}

func (s *Server) createRoute(w http.ResponseWriter, r *http.Request) {
	var route store.Route
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if route.Path == "" || route.Upstream == "" {
		writeError(w, http.StatusBadRequest, "path and upstream are required")
		return
	}
	if route.Method == "" {
		route.Method = "GET"
	}

	if err := s.store.CreateRoute(&route); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Hot reload proxy routes
	s.proxy.ReloadRoutes()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(route)
}

func (s *Server) updateRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var route store.Route
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	route.ID = id

	if err := s.store.UpdateRoute(&route); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.proxy.ReloadRoutes()
	json.NewEncoder(w).Encode(route)
}

func (s *Server) deleteRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteRoute(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	s.proxy.ReloadRoutes()
	w.WriteHeader(http.StatusNoContent)
}
