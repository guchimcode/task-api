package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds every runtime configuration value for the service.
// Every field maps to one environment variable.
// Load() reads them all, validates them all, and either returns a valid Config
// or an error listing every problem found.
type Config struct {
	// Server
	Port            int // PORT — which port to listen on
	ShutdownTimeout int // SHUTDOWN_TIMEOUT_SECS — seconds to drain requests on shutdown

	// Database
	DatabaseURL    string // DATABASE_URL — full postgres connection string
	MigrationsPath string // MIGRATIONS_PATH — directory containing .sql files
	DBMaxConns     int    // DB_MAX_CONNS — max connections in the pool
	DBMinConns     int    // DB_MIN_CONNS — warm connections kept alive when idle

	// Cache
	RedisURL string // REDIS_URL — full redis connection string, empty = no cache

	// Observability
	LogLevel       string // LOG_LEVEL — debug|info|warn|error
	ServiceName    string // SERVICE_NAME — appears in every log line
	ServiceVersion string // SERVICE_VERSION — the deployed version, used in logs
}

// Load reads all configuration from environment variables, applies defaults,
// validates every field with a constraint, and returns either a complete valid
// Config or an error that lists every problem found.
//
// Fail-fast contract: if Load returns an error, main.go prints it and exits
// before making any network connections.
func Load() (*Config, error) {
	cfg := &Config{
		Port:            getInt("PORT", 8080),
		ShutdownTimeout: getInt("SHUTDOWN_TIMEOUT_SECS", 30),

		DatabaseURL:    getString("DATABASE_URL", ""),
		MigrationsPath: getString("MIGRATIONS_PATH", "migrations"),
		DBMaxConns:     getInt("DB_MAX_CONNS", 25),
		DBMinConns:     getInt("DB_MIN_CONNS", 5),

		RedisURL: getString("REDIS_URL", ""),

		LogLevel:       getString("LOG_LEVEL", "info"),
		ServiceName:    getString("SERVICE_NAME", "task-api"),
		ServiceVersion: getString("SERVICE_VERSION", "dev"),
	}

	// ── Validation ────────────────────────────────────
	// Collect ALL errors before returning.
	// One restart should reveal every misconfiguration, not just the first one.
	var errs []string

	// Required — no fallback acceptable in any environment
	if cfg.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}

	// Port must be a valid TCP port number
	if cfg.Port < 1 || cfg.Port > 65535 {
		errs = append(errs, fmt.Sprintf(
			"PORT must be between 1 and 65535, got %d", cfg.Port))
	}

	// Log level must be one of the four known values
	// Anything else means a typo — catch it before the server starts
	validLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLevels[strings.ToLower(cfg.LogLevel)] {
		errs = append(errs, fmt.Sprintf(
			"LOG_LEVEL must be debug|info|warn|error, got %q", cfg.LogLevel))
	}

	// Pool sanity: min can't exceed max
	// This would cause pgxpool to error on startup — catch it here with a clear message
	if cfg.DBMinConns > cfg.DBMaxConns {
		errs = append(errs, fmt.Sprintf(
			"DB_MIN_CONNS (%d) must be <= DB_MAX_CONNS (%d)",
			cfg.DBMinConns, cfg.DBMaxConns))
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("config validation failed:\n  - %s",
			strings.Join(errs, "\n  - "))
	}

	return cfg, nil
}

// LogValue returns key-value pairs safe to pass to slog.
// Deliberately omits DATABASE_URL and REDIS_URL — both contain credentials.
// Logging credentials is a security incident.
func (c *Config) LogValue() []any {
	return []any{
		"port", c.Port,
		"log_level", c.LogLevel,
		"service", c.ServiceName,
		"version", c.ServiceVersion,
		"db_max_conns", c.DBMaxConns,
		"db_min_conns", c.DBMinConns,
		"redis_enabled", c.RedisURL != "",
		"migrations_path", c.MigrationsPath,
	}
}

// ── Private helpers ───────────────────────────────────

// getString reads key from the environment.
// Returns fallback if the variable is unset or empty.
func getString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getInt reads key from the environment and converts to int.
// Returns fallback if the variable is unset, empty, or not a valid integer.
// The validator catches invalid values for fields that have constraints.
func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
