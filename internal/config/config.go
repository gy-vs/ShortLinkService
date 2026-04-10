package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	ServerPort  string
	BaseURL     string
}

func Load() *Config {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/shortlink?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:" + port
	}

	return &Config{
		DatabaseURL: dbURL,
		ServerPort:  port,
		BaseURL:     baseURL,
	}
}
