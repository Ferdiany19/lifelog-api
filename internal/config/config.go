package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	DatabaseURL       string
	JWTSecret         string
	JWTExpiration     time.Duration
	DBMaxConns        int32
	DBMinConns        int32
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration
}

func Load() (Config, error) {
	databaseURL, ok := os.LookupEnv("DATABASE_URL")
	if !ok || databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	jwtSecret, ok := os.LookupEnv("JWT_SECRET")
	if !ok || len(jwtSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET is required and must be at least 32 characters")
	}
	jwtExpiration, err := durationEnv("JWT_EXPIRATION", 24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	if jwtExpiration <= 0 {
		return Config{}, fmt.Errorf("JWT_EXPIRATION must be greater than zero")
	}

	maxConns, err := intEnv("DB_MAX_CONNS", 5)
	if err != nil {
		return Config{}, err
	}
	minConns, err := intEnv("DB_MIN_CONNS", 1)
	if err != nil {
		return Config{}, err
	}
	if maxConns < 1 || minConns < 0 || minConns > maxConns {
		return Config{}, fmt.Errorf("DB_MIN_CONNS must be between 0 and DB_MAX_CONNS")
	}

	maxLifetime, err := durationEnv("DB_MAX_CONN_LIFETIME", 30*time.Minute)
	if err != nil {
		return Config{}, err
	}
	maxIdleTime, err := durationEnv("DB_MAX_CONN_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:              stringEnv("PORT", "8080"),
		DatabaseURL:       databaseURL,
		JWTSecret:         jwtSecret,
		JWTExpiration:     jwtExpiration,
		DBMaxConns:        int32(maxConns),
		DBMinConns:        int32(minConns),
		DBMaxConnLifetime: maxLifetime,
		DBMaxConnIdleTime: maxIdleTime,
	}, nil
}

func stringEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func intEnv(key string, fallback int) (int, error) {
	value := stringEnv(key, strconv.Itoa(fallback))
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := stringEnv(key, fallback.String())
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", key, err)
	}
	return parsed, nil
}
