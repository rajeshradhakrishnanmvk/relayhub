// Package config handles loading and validation of RelayHub server configuration.
package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config is the top-level server configuration.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Auth      AuthConfig      `yaml:"auth"`
	Backplane BackplaneConfig `yaml:"backplane"`
	Log       LogConfig       `yaml:"log"`
}

// ServerConfig holds HTTP/WebSocket server settings.
type ServerConfig struct {
	Port               int `yaml:"port"`
	MaxMessageSize     int `yaml:"maxMessageSize"`     // bytes
	PingIntervalSec    int `yaml:"pingIntervalSec"`
	PongTimeoutSec     int `yaml:"pongTimeoutSec"`
	ShutdownTimeoutSec int `yaml:"shutdownTimeoutSec"`
	MaxConnectionsPerInstance int `yaml:"maxConnectionsPerInstance"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	Enabled bool       `yaml:"enabled"`
	Method  string     `yaml:"method"` // "jwt", "apikey", "none"
	JWT     JWTConfig  `yaml:"jwt"`
	APIKeys []APIKey   `yaml:"apiKeys"`
}

// JWTConfig holds JWT-specific authentication settings.
type JWTConfig struct {
	Secret    string `yaml:"secret"`    // For HS256
	PublicKey string `yaml:"publicKey"` // For RS256
	Issuer    string `yaml:"issuer"`
	Audience  string `yaml:"audience"`
}

// APIKey represents a configured API key with an associated identity.
type APIKey struct {
	Key      string `yaml:"key"`
	Identity string `yaml:"identity"`
}

// BackplaneConfig holds backplane settings.
type BackplaneConfig struct {
	Type  string      `yaml:"type"` // "redis" or "local"
	Redis RedisConfig `yaml:"redis"`
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level  string `yaml:"level"`  // "debug", "info", "warn", "error"
	Format string `yaml:"format"` // "json", "text"
}

// Load reads configuration from a YAML file, then overlays environment variables.
func Load(path string) (*Config, error) {
	cfg := defaults()

	// Load from file if path provided
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config file: %w", err)
		}
	}

	// Overlay environment variables
	overlayEnv(cfg)

	return cfg, nil
}

// defaults returns a Config with sensible default values.
func defaults() *Config {
	return &Config{
		Server: ServerConfig{
			Port:               8080,
			MaxMessageSize:     65536, // 64KB
			PingIntervalSec:    30,
			PongTimeoutSec:     10,
			ShutdownTimeoutSec: 30,
			MaxConnectionsPerInstance: 10000,
		},
		Auth: AuthConfig{
			Enabled: false,
			Method:  "none",
		},
		Backplane: BackplaneConfig{
			Type: "local",
			Redis: RedisConfig{
				Addr: "localhost:6379",
				DB:   0,
			},
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
	}
}

// overlayEnv overrides config values with environment variables when set.
func overlayEnv(cfg *Config) {
	if v := os.Getenv("RELAYHUB_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}
	if v := os.Getenv("RELAYHUB_LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}
	if v := os.Getenv("RELAYHUB_LOG_FORMAT"); v != "" {
		cfg.Log.Format = v
	}
	if v := os.Getenv("RELAYHUB_AUTH_ENABLED"); v == "true" {
		cfg.Auth.Enabled = true
	}
	if v := os.Getenv("RELAYHUB_AUTH_METHOD"); v != "" {
		cfg.Auth.Method = v
	}
	if v := os.Getenv("RELAYHUB_JWT_SECRET"); v != "" {
		cfg.Auth.JWT.Secret = v
	}
	if v := os.Getenv("RELAYHUB_BACKPLANE_TYPE"); v != "" {
		cfg.Backplane.Type = v
	}
	if v := os.Getenv("RELAYHUB_REDIS_ADDR"); v != "" {
		cfg.Backplane.Redis.Addr = v
	}
	if v := os.Getenv("RELAYHUB_REDIS_PASSWORD"); v != "" {
		cfg.Backplane.Redis.Password = v
	}
}
