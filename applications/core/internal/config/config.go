package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const defaultLocalDatabaseURL = "postgres://postgres:admin@localhost:1000/berryfresh_db?sslmode=disable"

type Config struct {
	AppName          string
	AppEnv           string
	AppPort          string
	DatabaseURL      string
	DBProvider       string
	RabbitMQURL      string
	RabbitMQExchange string
	RedisURL         string
	JWTAccessSecret  string
	JWTRefreshSecret string
	CORSAllowOrigins string
}

func isPlaceholderURL(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return true
	}
	lower := strings.ToLower(trimmed)
	for _, marker := range []string{"placeholder", "your_", "your-", "changeme", "example.com"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func resolveDatabaseURL(appEnv string) (string, string) {
	// Saat test, selalu pakai DATABASE_URL eksplisit atau lokal localhost:1000 agar tidak menyentuh Neon.
	if appEnv == "test" {
		if dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); dbURL != "" && !isPlaceholderURL(dbURL) {
			return dbURL, "local"
		}
		return defaultLocalDatabaseURL, "local"
	}

	if neonURL := strings.TrimSpace(os.Getenv("NEON_DATABASE_URL")); !isPlaceholderURL(neonURL) {
		return neonURL, "neon"
	}
	if dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); !isPlaceholderURL(dbURL) {
		return dbURL, "url"
	}
	return defaultLocalDatabaseURL, "local"
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("[Config] No .env file found, using system environment variables")
	}

	appEnv := getEnv("APP_ENV", "development")
	if appEnv == "development" {
		_ = godotenv.Load(".env.neon")
	}
	dbURL, dbProvider := resolveDatabaseURL(appEnv)

	return &Config{
		AppName:          getEnv("APP_NAME", "Berry Fresh Core"),
		AppEnv:           appEnv,
		AppPort:          getEnv("APP_PORT", "8080"),
		DatabaseURL:      dbURL,
		DBProvider:       dbProvider,
		RabbitMQURL:      getEnv("RABBITMQ_URL", "amqp://guest:guest@127.0.0.1:5672/"),
		RabbitMQExchange: getEnv("RABBITMQ_EXCHANGE", "berryfresh.events"),
		RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTAccessSecret:  getEnv("JWT_ACCESS_SECRET", "berryfresh_jwt_access_secret_2026"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "berryfresh_jwt_refresh_secret_2026"),
		CORSAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "*"),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
