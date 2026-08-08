package config_test

import (
	"strings"
	"testing"

	"github.com/guchimcode/task-api/internal/config"
)

func TestLoad_ValidConfig(t *testing.T) {
	// set the minimum required fields
	t.Setenv("DATABASE_URL", "postgres://dev:dev@localhost:5432/tasks")
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want 9090", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

func TestLoad_Defaults(t *testing.T) {
	// only set the required field — everything else should use defaults
	t.Setenv("DATABASE_URL", "postgres://localhost/tasks")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("default Port = %d, want 8080", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("default LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 30 {
		t.Errorf("default ShutdownTimeout = %d, want 30", cfg.ShutdownTimeout)
	}
	if cfg.DBMaxConns != 25 {
		t.Errorf("default DBMaxConns = %d, want 25", cfg.DBMaxConns)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	// explicitly unset — t.Setenv("", "") would leave it set to empty string
	t.Setenv("DATABASE_URL", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("error should mention DATABASE_URL, got: %v", err)
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/tasks")
	t.Setenv("PORT", "99999") // above 65535

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid port, got nil")
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/tasks")
	t.Setenv("LOG_LEVEL", "verbose") // not a valid level

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid log level, got nil")
	}
}

func TestLoad_ConnectionPoolValidation(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/tasks")
	t.Setenv("DB_MIN_CONNS", "20")
	t.Setenv("DB_MAX_CONNS", "5") // min > max — impossible

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when min conns > max conns, got nil")
	}
}

func TestLoad_MultipleErrors(t *testing.T) {
	// three wrong values simultaneously
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PORT", "0")         // below 1
	t.Setenv("LOG_LEVEL", "loud") // not a valid level

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected multiple errors, got nil")
	}

	// the single error message must mention all three problems
	// this proves we collect all errors, not just the first
	msg := err.Error()
	for _, want := range []string{"DATABASE_URL", "PORT", "LOG_LEVEL"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error message missing %q\nfull error: %s", want, msg)
		}
	}
}

func TestLoad_RedisURLOptional(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/tasks")
	t.Setenv("REDIS_URL", "") // empty — should not error

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("empty REDIS_URL should not error, got: %v", err)
	}
	if cfg.RedisURL != "" {
		t.Errorf("RedisURL should be empty, got %q", cfg.RedisURL)
	}
}
