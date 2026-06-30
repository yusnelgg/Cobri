package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg := Load()

	if cfg.Environment != "development" {
		t.Errorf("expected development, got %s", cfg.Environment)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected 0.0.0.0, got %s", cfg.Server.Host)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected 8080, got %d", cfg.Server.Port)
	}
	if cfg.Database.Host != "localhost" {
		t.Errorf("expected localhost, got %s", cfg.Database.Host)
	}
	if cfg.Database.Port != 5432 {
		t.Errorf("expected 5432, got %d", cfg.Database.Port)
	}
	if cfg.Database.User != "cobri" {
		t.Errorf("expected cobri, got %s", cfg.Database.User)
	}
	if cfg.Database.Name != "cobri" {
		t.Errorf("expected cobri, got %s", cfg.Database.Name)
	}
	if cfg.NATS.URL != "nats://localhost:4222" {
		t.Errorf("expected nats://localhost:4222, got %s", cfg.NATS.URL)
	}
	if cfg.Webhook.MaxRetries != 5 {
		t.Errorf("expected 5, got %d", cfg.Webhook.MaxRetries)
	}
	if cfg.Blockchain.SolanaRPCURL != "https://api.mainnet-beta.solana.com" {
		t.Errorf("expected solana mainnet url, got %s", cfg.Blockchain.SolanaRPCURL)
	}
}

func TestLoadEnvOverride(t *testing.T) {
	os.Setenv("DB_HOST", "db.example.com")
	os.Setenv("DB_PORT", "15432")
	os.Setenv("JWT_SECRET", "custom-secret")
	os.Setenv("ENVIRONMENT", "production")
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("ENVIRONMENT")
	}()

	cfg := Load()

	if cfg.Database.Host != "db.example.com" {
		t.Errorf("expected db.example.com, got %s", cfg.Database.Host)
	}
	if cfg.Database.Port != 15432 {
		t.Errorf("expected 15432, got %d", cfg.Database.Port)
	}
	if cfg.JWT.Secret != "custom-secret" {
		t.Errorf("expected custom-secret, got %s", cfg.JWT.Secret)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected production, got %s", cfg.Environment)
	}
}

func TestDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "cobri",
		Password: "cobri",
		Name:     "cobri",
		SSLMode:  "disable",
	}
	expected := "host=localhost port=5432 user=cobri password=cobri dbname=cobri sslmode=disable"
	if dsn := cfg.DSN(); dsn != expected {
		t.Errorf("expected '%s', got '%s'", expected, dsn)
	}
}

func TestRedisAddr(t *testing.T) {
	cfg := RedisConfig{
		Host: "redis.example.com",
		Port: 6379,
	}
	expected := "redis.example.com:6379"
	if addr := cfg.Addr(); addr != expected {
		t.Errorf("expected '%s', got '%s'", expected, addr)
	}
}

func TestGetEnvFallback(t *testing.T) {
	result := getEnv("SOME_UNSET_VAR_12345", "default-value")
	if result != "default-value" {
		t.Errorf("expected default-value, got %s", result)
	}
}

func TestGetEnvOverride(t *testing.T) {
	os.Setenv("GETENV_TEST_KEY", "custom")
	defer os.Unsetenv("GETENV_TEST_KEY")

	result := getEnv("GETENV_TEST_KEY", "fallback")
	if result != "custom" {
		t.Errorf("expected custom, got %s", result)
	}
}

func TestGetEnvIntDefault(t *testing.T) {
	result := getEnvInt("SOME_UNSET_INT_12345", 42)
	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestGetEnvIntOverride(t *testing.T) {
	os.Setenv("GETENV_INT_TEST", "99")
	defer os.Unsetenv("GETENV_INT_TEST")

	result := getEnvInt("GETENV_INT_TEST", 42)
	if result != 99 {
		t.Errorf("expected 99, got %d", result)
	}
}

func TestGetEnvIntInvalid(t *testing.T) {
	os.Setenv("GETENV_INT_INVALID", "not-a-number")
	defer os.Unsetenv("GETENV_INT_INVALID")

	result := getEnvInt("GETENV_INT_INVALID", 42)
	if result != 42 {
		t.Errorf("expected fallback 42, got %d", result)
	}
}
