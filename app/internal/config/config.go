// Package config loads application settings from environment variables
// and sets up shared infrastructure such as the HTTP server and logger.
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application settings read from the environment.
type Config struct {
	// Port is the TCP port the HTTP server listens on (env: PORT, default "8080").
	Port string

	// Env is the runtime environment, e.g. "development" or "production"
	// (env: ENV, default "development"). It controls things like the log level.
	Env string

	DbURL string

	// PaymentProvider picks who charges the card (env: PAYMENT_PROVIDER,
	// default "simulator"). See payments.NewProvider for the names.
	PaymentProvider string
}

// MustConfig loads environment variables (from a .env file in the working
// directory, if one exists) and returns the populated Config.
//
// Variables already set in the process environment take precedence over
// values in .env. Missing optional variables fall back to their defaults.
// It panics if a required variable is not set.
func MustConfig() Config {
	godotenv.Load() // Load environment variables from .env file if it exists

	port := getEnv("PORT", false, "8080")
	env := getEnv("ENV", false, "development")
	dbURL := getEnv("DATABASE_URL", true, "")
	paymentProvider := getEnv("PAYMENT_PROVIDER", false, "simulator")

	return Config{
		Port:            port,
		Env:             env,
		DbURL:           dbURL,
		PaymentProvider: paymentProvider,
	}
}

// getEnv returns the value of the environment variable named by key.
//
// If the variable is unset or empty:
//   - when isRequired is true, it panics;
//   - otherwise, it returns defaultValue.
func getEnv(key string, isRequired bool, defaultValue string) string {
	value := os.Getenv(key)

	if isRequired && value == "" {
		panic("required environment variable not set: " + key)
	}

	if value != "" {
		return value
	}

	return defaultValue
}
