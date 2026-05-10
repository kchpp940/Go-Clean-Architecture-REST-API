package config

import (
	"os"
	"strings"
	"testing"
)

func TestGetEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected Environment
	}{
		{"empty defaults to local", "", EnvLocal},
		{"explicit local", "local", EnvLocal},
		{"dev alias", "dev", EnvLocal},
		{"development alias", "development", EnvLocal},
		{"case insensitive LOCAL", "LOCAL", EnvLocal},
		{"test env", "test", EnvTest},
		{"testing alias", "testing", EnvTest},
		{"production", "production", EnvProduction},
		{"prod alias", "prod", EnvProduction},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("APP_ENV", tt.envValue)
			defer os.Unsetenv("APP_ENV")

			got := GetEnvironment()
			if got != tt.expected {
				t.Errorf("GetEnvironment() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestValidateConfig_MissingRequiredFields(t *testing.T) {
	tests := []struct {
		name           string
		cfg            *Config
		wantMissing    []string
		wantErrContain string
	}{
		{
			name:        "nil config",
			cfg:         nil,
			wantMissing: nil,
		},
		{
			name: "missing jwt secret",
			cfg: &Config{
				Environment: EnvLocal,
				Postgres: PostgresConfig{
					PostgresqlHost:     "localhost",
					PostgresqlUser:     "user",
					PostgresqlPassword: "pass",
					PostgresqlDbname:   "db",
				},
			},
			wantMissing: []string{"JWT_SECRET_KEY"},
		},
		{
			name: "missing postgres host",
			cfg: &Config{
				Environment: EnvLocal,
				Server: ServerConfig{JwtSecretKey: "secret"},
				Postgres: PostgresConfig{
					PostgresqlUser:     "user",
					PostgresqlPassword: "pass",
					PostgresqlDbname:   "db",
				},
			},
			wantMissing: []string{"POSTGRES_HOST"},
		},
		{
			name: "missing multiple postgres fields",
			cfg: &Config{
				Environment: EnvLocal,
				Server:      ServerConfig{JwtSecretKey: "secret"},
				Postgres:    PostgresConfig{},
			},
			wantMissing: []string{"POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.cfg)

			if tt.cfg == nil {
				if err == nil {
					t.Error("ValidateConfig(nil) should return error")
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateConfig() should have returned error for missing fields: %v", tt.wantMissing)
			}

			errStr := err.Error()
			for _, field := range tt.wantMissing {
				if !strings.Contains(errStr, field) {
					t.Errorf("error message should contain %q, got: %s", field, errStr)
				}
			}
		})
	}
}

func TestValidateConfig_ValidConfig(t *testing.T) {
	cfg := &Config{
		Environment: EnvLocal,
		Server:      ServerConfig{JwtSecretKey: "test-secret-12345"},
		Postgres: PostgresConfig{
			PostgresqlHost:     "localhost",
			PostgresqlUser:     "postgres",
			PostgresqlPassword: "password",
			PostgresqlDbname:   "auth_db",
		},
	}

	err := ValidateConfig(cfg)
	if err != nil {
		t.Errorf("ValidateConfig() with valid config should return nil, got: %v", err)
	}
}
