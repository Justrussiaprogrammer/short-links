package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddr string
	BaseURL    string
	DSN        string
}

func getEnvDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func buildDSNFromEnv() string {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")
	ssl := getEnvDefault("DB_SSLMODE", "disable")

	if user == "" || host == "" || port == "" || name == "" {
		return ""
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		user, pass, host, port, name, ssl)
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		ServerAddr: getEnvDefault("SERVER_ADDR", ":8080"),
		BaseURL:    getEnvDefault("BASE_URL", "http://localhost:8080/r"),
		DSN:        buildDSNFromEnv(),
	}

	if cfg.DSN == "" {
		return nil, fmt.Errorf("ошибка построения строки подключения (DSN)")
	}

	return cfg, nil
}
