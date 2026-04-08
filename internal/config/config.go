package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port     string
	Database string
}

func Load() (Config, error) {
	cfg := Config{
		Port:     getEnv("APP_PORT", "8080"),
		Database: os.Getenv("DATABASE_URL"),
	}
	if cfg.Database == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
