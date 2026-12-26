package config

import (
	"os"
	"github.com/joho/godotenv"
)


type Config struct {
	AppPort string
	DatabaseURL string
	AIServiceURL string
}

func Load() Config {
	_ = godotenv.Load() 
	return Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/mydb?sslmode=disable"),
		AIServiceURL: getEnv("AI_SERVICE_URL", "http://localhost:8000/api/predict"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}