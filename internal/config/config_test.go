package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Set required environment variables for testing
	os.Setenv("JWT_SECRET", "test-secret-key")
	os.Setenv("DB_PASSWORD", "test-password")
	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("DB_PASSWORD")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Test default values
	if cfg.Server.Port != "8080" {
		t.Errorf("Expected server port 8080, got %s", cfg.Server.Port)
	}

	if cfg.Database.Host != "localhost" {
		t.Errorf("Expected database host localhost, got %s", cfg.Database.Host)
	}

	if cfg.JWT.Secret != "test-secret-key" {
		t.Errorf("Expected JWT secret test-secret-key, got %s", cfg.JWT.Secret)
	}

	if cfg.JWT.ExpirationTime != 24*time.Hour {
		t.Errorf("Expected JWT expiration 24h, got %v", cfg.JWT.ExpirationTime)
	}
}

func TestValidation(t *testing.T) {
	// Test missing JWT secret
	cfg := &Config{
		JWT: JWTConfig{
			Secret: "your-secret-key", // Default value should fail validation
		},
		Database: DatabaseConfig{
			Password: "test-password",
		},
	}

	err := cfg.validate()
	if err == nil {
		t.Error("Expected validation error for default JWT secret")
	}

	// Test missing database password
	cfg = &Config{
		JWT: JWTConfig{
			Secret: "valid-secret",
		},
		Database: DatabaseConfig{
			Password: "", // Empty password should fail
		},
	}

	err = cfg.validate()
	if err == nil {
		t.Error("Expected validation error for empty database password")
	}
}

func TestGetDSN(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			DBName:   "testdb",
			SSLMode:  "disable",
		},
	}

	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	actual := cfg.GetDSN()

	if actual != expected {
		t.Errorf("Expected DSN %s, got %s", expected, actual)
	}
}

func TestGetRedisAddr(t *testing.T) {
	cfg := &Config{
		Redis: RedisConfig{
			Host: "localhost",
			Port: "6379",
		},
	}

	expected := "localhost:6379"
	actual := cfg.GetRedisAddr()

	if actual != expected {
		t.Errorf("Expected Redis address %s, got %s", expected, actual)
	}
}