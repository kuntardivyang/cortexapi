package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

func New(dsn string) (*Store, error) {
	dir := filepath.Dir(dsn)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	db, err := sql.Open("sqlite", dsn+"?_journal_mode=WAL&_busy_timeout=5000&_synchronous=NORMAL")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1) // SQLite single-writer
	db.SetMaxIdleConns(2)

	s := &Store{DB: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return s, nil
}

func (s *Store) Close() error {
	return s.DB.Close()
}

func (s *Store) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS routes (
			id          TEXT PRIMARY KEY,
			path        TEXT NOT NULL,
			method      TEXT NOT NULL,
			upstream    TEXT NOT NULL,
			middleware  TEXT NOT NULL DEFAULT '[]',
			strip_path  INTEGER DEFAULT 0,
			timeout_ms  INTEGER DEFAULT 30000,
			retries     INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS consumers (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL,
			api_key     TEXT UNIQUE,
			rate_limit  INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS request_logs (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp       DATETIME NOT NULL,
			route_id        TEXT NOT NULL,
			consumer_id     TEXT,
			method          TEXT NOT NULL,
			path            TEXT NOT NULL,
			status_code     INTEGER NOT NULL,
			latency_ms      REAL NOT NULL,
			request_size    INTEGER,
			response_size   INTEGER,
			ip              TEXT,
			user_agent      TEXT,
			error           TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON request_logs(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_route ON request_logs(route_id, timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_consumer ON request_logs(consumer_id, timestamp)`,
		`CREATE TABLE IF NOT EXISTS traffic_samples (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			route_id        TEXT NOT NULL,
			method          TEXT NOT NULL,
			request_headers TEXT,
			request_body    TEXT,
			response_status INTEGER,
			response_headers TEXT,
			response_body   TEXT,
			captured_at     DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS anomaly_events (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp   DATETIME NOT NULL,
			route_id    TEXT,
			consumer_id TEXT,
			anomaly_type TEXT NOT NULL,
			score       REAL NOT NULL,
			details     TEXT,
			resolved    INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS adaptive_baselines (
			consumer_id  TEXT NOT NULL,
			route_id     TEXT,
			window_start DATETIME NOT NULL,
			request_count INTEGER,
			avg_latency   REAL,
			error_rate    REAL,
			stddev_count  REAL,
			PRIMARY KEY (consumer_id, COALESCE(route_id, ''), window_start)
		)`,
	}

	for _, m := range migrations {
		if _, err := s.DB.Exec(m); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}
	return nil
}
