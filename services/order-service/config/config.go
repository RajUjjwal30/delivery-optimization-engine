// Package config holds all configuration for this service.
// It reads from environment variables which come from:
//   - .env file (local development)
//   - Kubernetes Secrets/ConfigMaps (production)
//
// Spring Boot equivalent:
//
//	@ConfigurationProperties(prefix = "app")
//	public class AppConfig { ... }
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds every configuration value this service needs.
// All fields are strings or primitives — no magic, no reflection.
//
// Spring Boot equivalent:
//
//	@ConfigurationProperties
//	public class AppConfig {
//	    private String databaseUrl;
//	    private String port;
//	}
type Config struct {
	Environment string
	Port        string
	DatabaseURL string
}

// Load reads the .env file first, then reads environment variables.
// Environment variables always win over .env file values.
// This is the 12-factor app principle: config comes from the environment.
//
// Spring Boot equivalent:
//
//	Spring Boot does this automatically.
//	In Go you do it explicitly — nothing is hidden.
func Load() *Config {
	// godotenv.Load() reads .env file and sets each line as an env variable.
	// If .env file does not exist (production), this silently does nothing.
	// That is correct behavior — in production, real env vars are already set.
	err := godotenv.Load()
	if err != nil {
		// In production .env does not exist so we just log a warning, not fatal.
		// log.Fatal would crash the service — wrong behavior for production.
		log.Println("no .env file found, reading from environment directly")
	}

	cfg := &Config{
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		Port:        getEnvOrDefault("PORT", "8080"),
		DatabaseURL: getEnvOrDefault("DATABASE_URL", ""),
	}

	// DATABASE_URL is mandatory. Service cannot run without a database.
	// Fail fast: crash immediately with a clear message.
	// Better to crash at startup than to crash on first request.
	//
	// Spring Boot equivalent:
	//   Spring Boot also crashes at startup if datasource URL is missing.
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	return cfg
}

// getEnvOrDefault returns the environment variable value,
// or the defaultValue if the variable is not set or is empty.
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	// os.Getenv returns empty string if variable is not set.
	if value == "" {
		return defaultValue
	}
	return value
}
