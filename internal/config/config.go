package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PostgresDSN string
	JWTSecret   string
	ServerPort  string
	RedisAddr   string
}

func extractEnv(key string) (string, error) {
	val := os.Getenv(key)

	if val == "" {
		return "", fmt.Errorf("Missing required env")
	}

	return val, nil
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("Failed to load env")
	}

	dsn, err := extractEnv("POSTGRES_DSN")
	if err != nil {
		return Config{}, err
	}

	jwtSecret, err := extractEnv("JWT_SECRET")
	if err != nil {
		return Config{}, err
	}

	port, err := extractEnv("PORT")
	if err != nil {
		return Config{}, err
	}

	redisAddr, err := extractEnv("REDIS_ADDR")
	if err != nil {
		return Config{}, err
	}

	return Config{
		PostgresDSN: dsn,
		JWTSecret:   jwtSecret,
		ServerPort:  port,
		RedisAddr:   redisAddr,
	}, nil
}

