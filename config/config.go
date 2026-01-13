package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Kafka    KafkaConfig
	GitHub   GitHubConfig
}

type AppConfig struct {
	Port     string
	LogLevel string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

type KafkaConfig struct {
	Broker string
	Topic  string
}

type GitHubConfig struct {
	Token string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}

	cfg.App.Port = getEnv("APP_PORT", ":3000")
	cfg.App.LogLevel = getEnv("APP_LOG_LEVEL", "info")

	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	portStr := getEnv("DB_PORT", "5432")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}
	cfg.Database.Port = port
	cfg.Database.User = getEnv("DB_USER", "postgres")
	cfg.Database.Password = getEnv("DB_PASSWORD", "postgres")
	cfg.Database.DBName = getEnv("DB_NAME", "postgres")

	cfg.Kafka.Broker = getEnv("KAFKA_BROKER", "localhost:9092")
	cfg.Kafka.Topic = getEnv("KAFKA_TOPIC", "repo-events")

	cfg.GitHub.Token = getEnv("GITHUB_TOKEN", "")

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
