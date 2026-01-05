package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	LogLevel slog.Level

	// Database
	PGHost        string
	PGPort        string
	PGDB          string
	PGUser        string
	PGPassword    string
	PGSSLMode     string
	PGLocal       bool
	PGTLSCert     string
	PGTLSKey      string
	PGSSLRootCert string
}

func Load() *Config {
	cfg := &Config{
		// Server
		LogLevel: getEnvLogLevel("LOG_LEVEL", slog.LevelInfo),

		// Database
		PGHost:        getEnv("PG_HOST", "localhost"),
		PGPort:        getEnv("PG_PORT", "5432"),
		PGDB:          getEnv("PG_DB", "orbis"),
		PGUser:        getEnv("PG_USER", "user"),
		PGPassword:    getEnv("PG_PASSWORD", "password"),
		PGSSLMode:     getEnv("PG_SSLMODE", "verify-full"),
		PGLocal:       getEnvBool("PG_LOCAL", false),
		PGTLSCert:     getEnv("PG_CLIENT_CERT", "/certs/tls.crt"),
		PGTLSKey:      getEnv("PG_CLIENT_KEY", "/certs/tls.key"),
		PGSSLRootCert: getEnv("PG_SSLROOTCERT", "/certs/ca.crt"),
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		panic(fmt.Sprintf("Invalid configuration: %v", err))
	}

	return cfg
}

func (c *Config) Validate() error {
	// Validate database configuration
	if c.PGHost == "" {
		return fmt.Errorf("PG_HOST cannot be empty")
	}
	if c.PGPort == "" {
		return fmt.Errorf("PG_PORT cannot be empty")
	}
	if portNum, err := strconv.Atoi(c.PGPort); err != nil || portNum < 1 || portNum > 65535 {
		return fmt.Errorf("PG_PORT must be a valid port number (1-65535), got: %s", c.PGPort)
	}
	if c.PGDB == "" {
		return fmt.Errorf("PG_DB cannot be empty")
	}
	if c.PGUser == "" {
		return fmt.Errorf("PG_USER cannot be empty")
	}
	if !c.PGLocal && c.PGPassword == "" {
		return fmt.Errorf("PG_PASSWORD cannot be empty when PG_LOCAL is false")
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseBool(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvLogLevel(key string, fallback slog.Level) slog.Level {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		switch strings.ToUpper(strings.TrimSpace(v)) {
		case "DEBUG":
			return slog.LevelDebug
		case "INFO":
			return slog.LevelInfo
		case "WARN", "WARNING":
			return slog.LevelWarn
		case "ERROR":
			return slog.LevelError
		default:
			// If invalid, return fallback
			return fallback
		}
	}
	return fallback
}
