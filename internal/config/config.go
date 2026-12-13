package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort   string
	WorkerCount  int
	QueueCapacity int
}

func LoadConfig() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		WorkerCount:   getEnvInt("WORKER_COUNT", 3),
		QueueCapacity: getEnvInt("QUEUE_CAPACITY", 10),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
