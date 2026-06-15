package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           string
	DatabaseDSN    string
	AutoMigrate    bool
	JWTSecret      string
	FraudThreshold string
}

func Load() Config {
	return Config{
		Port: getEnv("PORT", "8081"),
		DatabaseDSN: getEnv(
			"DATABASE_DSN",
			"host=localhost user=postgres password=postgres dbname=banking-system-go port=5432 sslmode=disable TimeZone=Europe/Skopje",
		),
		AutoMigrate:    getBoolEnv("DATABASE_AUTO_MIGRATE", true),
		JWTSecret:      getEnv("JWT_SECRET", "404E635266556A586E3272357538782F413F4428472B4B6250645367566B5970"),
		FraudThreshold: getEnv("FRAUD_THRESHOLD", "10000"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getBoolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
