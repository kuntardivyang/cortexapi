package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Route struct {
	ID         string          `json:"id"`
	Path       string          `json:"path"`
	Method     string          `json:"method"`
	Upstream   string          `json:"upstream"`
	Middleware json.RawMessage `json:"middleware"`
	StripPath  bool            `json:"strip_path"`
	TimeoutMs  int             `json:"timeout_ms"`
	Retries    int             `json:"retries"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (s *Store) ListRoutes() ([]Route, error) {
	rows, err := s.DB.Query(`SELECT id, path, method, upstream, middleware, strip_path, timeout_ms, retries, created_at, updated_at FROM routes ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []Route
	for rows.Next() {
		var r Route
		var stripPath int
		if err := rows.Scan(&r.ID, &r.Path, &r.Method, &r.Upstream, &r.Middleware, &stripPath, &r.TimeoutMs, &r.Retries, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.StripPath = stripPath == 1
		routes = append(routes, r)
	}
	return routes, nil
}

func (s *Store) GetRoute(id string) (*Route, error) {
	var r Route
	var stripPath int
	err := s.DB.QueryRow(`SELECT id, path, method, upstream, middleware, strip_path, timeout_ms, retries, created_at, updated_at FROM routes WHERE id = ?`, id).
		Scan(&r.ID, &r.Path, &r.Method, &r.Upstream, &r.Middleware, &stripPath, &r.TimeoutMs, &r.Retries, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.StripPath = stripPath == 1
	return &r, nil
}

func (s *Store) CreateRoute(r *Route) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	if r.Middleware == nil {
		r.Middleware = json.RawMessage("[]")
	}
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now

	stripPath := 0
	if r.StripPath {
		stripPath = 1
	}

	_, err := s.DB.Exec(`INSERT INTO routes (id, path, method, upstream, middleware, strip_path, timeout_ms, retries, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.Path, r.Method, r.Upstream, string(r.Middleware), stripPath, r.TimeoutMs, r.Retries, r.CreatedAt, r.UpdatedAt)
	return err
}

func (s *Store) UpdateRoute(r *Route) error {
	r.UpdatedAt = time.Now()
	stripPath := 0
	if r.StripPath {
		stripPath = 1
	}

	res, err := s.DB.Exec(`UPDATE routes SET path=?, method=?, upstream=?, middleware=?, strip_path=?, timeout_ms=?, retries=?, updated_at=? WHERE id=?`,
		r.Path, r.Method, r.Upstream, string(r.Middleware), stripPath, r.TimeoutMs, r.Retries, r.UpdatedAt, r.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("route not found")
	}
	return nil
}

func (s *Store) DeleteRoute(id string) error {
	res, err := s.DB.Exec(`DELETE FROM routes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("route not found")
	}
	return nil
}
