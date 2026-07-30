package config

import (
	"os"
	"strings"
)

type Config struct {
	PostgresDSN   string
	RedisAddr     string
	KafkaBrokers  []string
	KafkaTopic    string
	KafkaGroup    string
	APIAddr       string
	ProcessorAddr string
	OTLPEndpoint  string
}

func Load() Config {
	return Config{
		PostgresDSN:   env("POSTGRES_DSN", "postgres://eventflow:eventflow@localhost:5432/eventflow?sslmode=disable"),
		RedisAddr:     env("REDIS_ADDR", "localhost:6379"),
		KafkaBrokers:  strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:    env("KAFKA_TOPIC", "events"),
		KafkaGroup:    env("KAFKA_GROUP", "eventflow-processor"),
		APIAddr:       env("API_ADDR", ":8080"),
		ProcessorAddr: env("PROCESSOR_ADDR", ":8081"),
		OTLPEndpoint:  env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
