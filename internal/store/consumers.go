package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Consumer struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key,omitempty"`
	RateLimit int       `json:"rate_limit"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) ListConsumers() ([]Consumer, error) {
	rows, err := s.DB.Query(`SELECT id, name, rate_limit, created_at FROM consumers ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consumers []Consumer
	for rows.Next() {
		var c Consumer
		if err := rows.Scan(&c.ID, &c.Name, &c.RateLimit, &c.CreatedAt); err != nil {
			return nil, err
		}
		consumers = append(consumers, c)
	}
	return consumers, nil
}

func (s *Store) GetConsumer(id string) (*Consumer, error) {
	var c Consumer
	err := s.DB.QueryRow(`SELECT id, name, rate_limit, created_at FROM consumers WHERE id = ?`, id).
		Scan(&c.ID, &c.Name, &c.RateLimit, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetConsumerByAPIKey(apiKey string) (*Consumer, error) {
	hash := hashAPIKey(apiKey)
	var c Consumer
	err := s.DB.QueryRow(`SELECT id, name, rate_limit, created_at FROM consumers WHERE api_key = ?`, hash).
		Scan(&c.ID, &c.Name, &c.RateLimit, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) CreateConsumer(c *Consumer) (string, error) {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	c.CreatedAt = time.Now()

	rawKey := generateAPIKey()
	hashedKey := hashAPIKey(rawKey)

	_, err := s.DB.Exec(`INSERT INTO consumers (id, name, api_key, rate_limit, created_at) VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.Name, hashedKey, c.RateLimit, c.CreatedAt)
	if err != nil {
		return "", err
	}
	return rawKey, nil
}

func (s *Store) DeleteConsumer(id string) error {
	res, err := s.DB.Exec(`DELETE FROM consumers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("consumer not found")
	}
	return nil
}

func generateAPIKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "cx_" + hex.EncodeToString(b)
}

func hashAPIKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}
