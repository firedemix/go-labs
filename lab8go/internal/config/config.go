package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Addr        string
}

func Load() Config {
	_ = godotenv.Load()
	cfg := Config{
		DatabaseURL: getenv("DATABASE_URL", "postgres://lab8:lab8@localhost:5432/lab8?sslmode=disable"),
		Addr:        getenv("ADDR", ":8080"),
	}
	return cfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}