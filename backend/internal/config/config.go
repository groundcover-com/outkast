package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabasePath    string
	Port            string
	LogLevel        string
	ScraperInterval int
}

func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		DatabasePath:    getEnv("DATABASE_PATH", "./outkast.db"),
		Port:            getEnv("PORT", "9090"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		ScraperInterval: getEnvAsInt("SCRAPER_INTERVAL", 300),
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

