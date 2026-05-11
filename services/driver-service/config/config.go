package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment   string
	Port          string
	MongoURI      string
	MongoDatabase string
	RedisAddress  string
	RedisPassword string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found, reading from environment directly")
	}

	cfg := &Config{
		Environment:   getEnvOrDefault("ENVIRONMENT", "development"),
		Port:          getEnvOrDefault("PORT", "8081"),
		MongoURI:      getEnvOrDefault("MONGO_URI", ""),
		MongoDatabase: getEnvOrDefault("MONGO_DATABASE", "delivery_db"),
		RedisAddress:  getEnvOrDefault("REDIS_ADDRESS", "localhost:6379"),
		RedisPassword: getEnvOrDefault("REDIS_PASSWORD", ""),
	}
	if cfg.MongoURI == "" {
		log.Fatal("MONGO_URI environment variable is required")
	}

	return cfg
}

func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
