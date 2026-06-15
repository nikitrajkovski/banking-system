package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("DATABASE_AUTO_MIGRATE", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("FRAUD_THRESHOLD", "")

	cfg := Load()

	if cfg.Port != "8081" {
		t.Fatalf("expected default port 8081, got %q", cfg.Port)
	}
	if cfg.DatabaseDSN == "" {
		t.Fatal("expected default database DSN")
	}
	if !cfg.AutoMigrate {
		t.Fatal("expected auto migrate to be enabled by default")
	}
	if cfg.JWTSecret == "" {
		t.Fatal("expected default JWT secret")
	}
	if cfg.FraudThreshold != "10000" {
		t.Fatalf("expected default fraud threshold 10000, got %q", cfg.FraudThreshold)
	}
}

func TestLoadEnvironmentOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_DSN", "host=test dbname=banking")
	t.Setenv("DATABASE_AUTO_MIGRATE", "false")
	t.Setenv("JWT_SECRET", "secret")
	t.Setenv("FRAUD_THRESHOLD", "25000")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Fatalf("expected port override, got %q", cfg.Port)
	}
	if cfg.DatabaseDSN != "host=test dbname=banking" {
		t.Fatalf("expected database DSN override, got %q", cfg.DatabaseDSN)
	}
	if cfg.AutoMigrate {
		t.Fatal("expected auto migrate override to be false")
	}
	if cfg.JWTSecret != "secret" {
		t.Fatalf("expected JWT secret override, got %q", cfg.JWTSecret)
	}
	if cfg.FraudThreshold != "25000" {
		t.Fatalf("expected fraud threshold override, got %q", cfg.FraudThreshold)
	}
}

func TestLoadInvalidBooleanFallsBackToDefault(t *testing.T) {
	t.Setenv("DATABASE_AUTO_MIGRATE", "not-a-bool")

	cfg := Load()

	if !cfg.AutoMigrate {
		t.Fatal("expected invalid auto migrate value to fall back to true")
	}
}
