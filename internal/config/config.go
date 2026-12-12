package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ServiceName string
	HTTPAddr    string
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{
		ServiceName: strings.TrimSpace(os.Getenv("SERVICE_NAME")),
		HTTPAddr:    strings.TrimSpace(os.Getenv("HTTP_ADDR")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "payments"
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL must be set")
	}
	return cfg, nil
}
