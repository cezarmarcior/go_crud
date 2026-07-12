package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server  ServerConfig
	Backend BackendConfig
}

type ServerConfig struct {
	Host string
	Port string
}

type BackendConfig struct {
	URL string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host: getEnv("BFF_HOST", "0.0.0.0"),
			Port: getEnv("BFF_PORT", "8081"),
		},
		Backend: BackendConfig{
			URL: getEnv("BACKEND_URL", "http://localhost:8080"),
		},
	}

	if cfg.Backend.URL == "" {
		return nil, fmt.Errorf("BACKEND_URL é obrigatório")
	}

	return cfg, nil
}

func (c *Config) ServerAddress() string {
	return fmt.Sprintf("%s:%s", c.Server.Host, c.Server.Port)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
