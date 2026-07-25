// Package config loads agent runtime settings.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level agent configuration.
type Config struct {
	Server   ServerConfig   `yaml:"server" json:"server"`
	Security SecurityConfig `yaml:"security" json:"security"`
	Capture  CaptureConfig  `yaml:"capture" json:"capture"`
}

// ServerConfig controls listeners.
type ServerConfig struct {
	HTTPAddr string `yaml:"http_addr" json:"http_addr"`
	WSPath   string `yaml:"ws_path" json:"ws_path"`
	GRPCAddr string `yaml:"grpc_addr" json:"grpc_addr"`
}

// SecurityConfig controls auth.
type SecurityConfig struct {
	Token string `yaml:"token" json:"token"`
}

// CaptureConfig controls screenshot defaults.
type CaptureConfig struct {
	DefaultFormat  string        `yaml:"default_format" json:"default_format"`
	JPEGQuality    int           `yaml:"jpeg_quality" json:"jpeg_quality"`
	StreamInterval time.Duration `yaml:"stream_interval" json:"stream_interval"`
}

// Default returns sane defaults.
func Default() Config {
	return Config{
		Server: ServerConfig{
			HTTPAddr: ":8080",
			WSPath:   "/api/v1/ws",
			GRPCAddr: ":9090",
		},
		Security: SecurityConfig{},
		Capture: CaptureConfig{
			DefaultFormat:  "png",
			JPEGQuality:    85,
			StreamInterval: 200 * time.Millisecond,
		},
	}
}

// Load reads YAML from path. Missing file returns defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("config: read: %w", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("config: parse: %w", err)
	}
	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	d := Default()
	if c.Server.HTTPAddr == "" {
		c.Server.HTTPAddr = d.Server.HTTPAddr
	}
	if c.Server.WSPath == "" {
		c.Server.WSPath = d.Server.WSPath
	}
	if c.Server.GRPCAddr == "" {
		c.Server.GRPCAddr = d.Server.GRPCAddr
	}
	if c.Capture.DefaultFormat == "" {
		c.Capture.DefaultFormat = d.Capture.DefaultFormat
	}
	if c.Capture.JPEGQuality <= 0 || c.Capture.JPEGQuality > 100 {
		c.Capture.JPEGQuality = d.Capture.JPEGQuality
	}
	if c.Capture.StreamInterval <= 0 {
		c.Capture.StreamInterval = d.Capture.StreamInterval
	}
}
