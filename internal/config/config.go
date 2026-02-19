package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Proxy    ProxyConfig    `yaml:"proxy"`
	Admin    AdminConfig    `yaml:"admin"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	AI       AIConfig       `yaml:"ai"`
	Logging  LoggingConfig  `yaml:"logging"`
	Metrics  MetricsConfig  `yaml:"metrics"`
}

type ProxyConfig struct {
	Listen       string        `yaml:"listen"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	MaxBodySize  string        `yaml:"max_body_size"`
}

type AdminConfig struct {
	Listen string     `yaml:"listen"`
	Auth   AuthConfig `yaml:"auth"`
}

type AuthConfig struct {
	Type     string `yaml:"type"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

type RedisConfig struct {
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type AIConfig struct {
	Provider          string              `yaml:"provider"`
	APIKey            string              `yaml:"api_key"`
	Model             string              `yaml:"model"`
	AutoDocs          AutoDocsConfig      `yaml:"auto_docs"`
	AnomalyDetection  AnomalyConfig       `yaml:"anomaly_detection"`
	AdaptiveRateLimit AdaptiveRateConfig  `yaml:"adaptive_rate_limit"`
}

type AutoDocsConfig struct {
	Enabled             bool          `yaml:"enabled"`
	SampleRate          int           `yaml:"sample_rate"`
	RegenerateInterval  string        `yaml:"regenerate_interval"`
	RedactHeaders       []string      `yaml:"redact_headers"`
	RedactBodyFields    []string      `yaml:"redact_body_fields"`
}

type AnomalyConfig struct {
	Enabled         bool    `yaml:"enabled"`
	Threshold       float64 `yaml:"threshold"`
	TrainingWindow  string  `yaml:"training_window"`
	RetrainInterval string  `yaml:"retrain_interval"`
	AlertWebhook    string  `yaml:"alert_webhook"`
}

type AdaptiveRateConfig struct {
	Enabled          bool    `yaml:"enabled"`
	LearningWindow   string  `yaml:"learning_window"`
	BufferMultiplier float64 `yaml:"buffer_multiplier"`
	MinSamples       int     `yaml:"min_samples"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type MetricsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Listen  string `yaml:"listen"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Expand environment variables
	expanded := os.ExpandEnv(string(data))

	cfg := &Config{}
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, err
	}

	setDefaults(cfg)
	return cfg, nil
}

func setDefaults(cfg *Config) {
	if cfg.Proxy.Listen == "" {
		cfg.Proxy.Listen = ":8080"
	}
	if cfg.Proxy.ReadTimeout == 0 {
		cfg.Proxy.ReadTimeout = 30 * time.Second
	}
	if cfg.Proxy.WriteTimeout == 0 {
		cfg.Proxy.WriteTimeout = 30 * time.Second
	}
	if cfg.Admin.Listen == "" {
		cfg.Admin.Listen = ":9090"
	}
	if cfg.Database.Driver == "" {
		cfg.Database.Driver = "sqlite"
	}
	if cfg.Database.DSN == "" {
		cfg.Database.DSN = "./data/cortexapi.db"
	}
	if cfg.Redis.Address == "" {
		cfg.Redis.Address = "localhost:6379"
	}
	if cfg.Metrics.Listen == "" {
		cfg.Metrics.Listen = ":9100"
	}
	if cfg.AI.Model == "" {
		cfg.AI.Model = "claude-haiku-4-5-20251001"
	}
	if cfg.AI.AutoDocs.SampleRate == 0 {
		cfg.AI.AutoDocs.SampleRate = 10
	}
	if cfg.AI.AnomalyDetection.Threshold == 0 {
		cfg.AI.AnomalyDetection.Threshold = 0.7
	}
	if cfg.AI.AdaptiveRateLimit.BufferMultiplier == 0 {
		cfg.AI.AdaptiveRateLimit.BufferMultiplier = 1.5
	}
	if cfg.AI.AdaptiveRateLimit.MinSamples == 0 {
		cfg.AI.AdaptiveRateLimit.MinSamples = 100
	}
}
