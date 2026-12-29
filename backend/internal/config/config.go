package config

import (
	"os"
	"github.com/joho/godotenv"
)


type Config struct {
	AppPort string
	DatabaseURL string
	AIServiceURL string
	RedisAddr string
	CORSOrigin string
}

func Load() Config {
	_ = godotenv.Load() 
	postgresPort := getEnv("POSTGRES_PORT", "5432")
	postgresHost := getEnv("POSTGRES_HOST", "localhost")
	postgresUser := getEnv("POSTGRES_USER", "postgres")
	postgresPassword := getEnv("POSTGRES_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "mydb")
	dbURL := "postgres://" + postgresUser + ":" + postgresPassword + "@" + postgresHost + ":" + postgresPort + "/" + dbName + "?sslmode=disable"
	return Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DatabaseURL: dbURL,
		AIServiceURL: getEnv("AI_SERVICE_URL", "http://localhost:8000/api/predict"),
		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),
		CORSOrigin: getEnv("CORS_ALLOWED_ORIGIN", "*"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}