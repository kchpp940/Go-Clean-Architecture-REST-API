package config

import (
	"os"
	"strings"
	"testing"
)

func TestGetConfigPath(t *testing.T) {
	tests := []struct {
		name     string
		env      Environment
		expected string
	}{
		{
			name:     "local environment",
			env:      EnvLocal,
			expected: "config-local",
		},
		{
			name:     "test environment",
			env:      EnvTest,
			expected: "config-test",
		},
		{
			name:     "production environment",
			env:      EnvProduction,
			expected: "config-production",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetConfigPath(tt.env)
			if got != tt.expected {
				t.Errorf("GetConfigPath(%v) = %v, want %v", tt.env, got, tt.expected)
			}
		})
	}
}

func TestEnvironmentConfigFilesExist(t *testing.T) {
	envs := []Environment{EnvLocal, EnvTest, EnvProduction}

	for _, env := range envs {
		t.Run(env.String()+" config file exists", func(t *testing.T) {
			configName := "config-" + env.String()
			v, err := LoadConfig(configName)
			if err != nil {
				t.Errorf("Failed to load config for environment %s: %v", env, err)
			}
			if v == nil {
				t.Errorf("Loaded config for environment %s is nil", env)
			}
		})
	}
}

func TestLoadConfig_EnvVarOverrides(t *testing.T) {
	envVarsToRestore := []string{"APP_ENV", "JWT_SECRET_KEY", "POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "REDIS_ADDR"}
	for _, envVar := range envVarsToRestore {
		if val, ok := os.LookupEnv(envVar); ok {
			defer os.Setenv(envVar, val)
		} else {
			defer os.Unsetenv(envVar)
		}
		os.Unsetenv(envVar)
	}

	os.Setenv("APP_ENV", "test")

	os.Setenv("JWT_SECRET_KEY", "test-jwt-secret-from-env")
	os.Setenv("POSTGRES_HOST", "env-postgres-host")
	os.Setenv("POSTGRES_USER", "env-postgres-user")
	os.Setenv("POSTGRES_PASSWORD", "env-postgres-password")
	os.Setenv("POSTGRES_DB", "env-postgres-db")
	os.Setenv("REDIS_ADDR", "env-redis-host:6379")

	cfg, err := LoadAndValidateConfig()
	if err != nil {
		t.Fatalf("LoadAndValidateConfig failed: %v", err)
	}

	if cfg.Server.JwtSecretKey != "test-jwt-secret-from-env" {
		t.Errorf("JwtSecretKey should be overridden by env var, got: %s", cfg.Server.JwtSecretKey)
	}

	if cfg.Postgres.PostgresqlHost != "env-postgres-host" {
		t.Errorf("PostgresqlHost should be overridden by env var, got: %s", cfg.Postgres.PostgresqlHost)
	}

	if cfg.Postgres.PostgresqlUser != "env-postgres-user" {
		t.Errorf("PostgresqlUser should be overridden by env var, got: %s", cfg.Postgres.PostgresqlUser)
	}

	if cfg.Postgres.PostgresqlPassword != "env-postgres-password" {
		t.Errorf("PostgresqlPassword should be overridden by env var, got: %s", cfg.Postgres.PostgresqlPassword)
	}

	if cfg.Postgres.PostgresqlDbname != "env-postgres-db" {
		t.Errorf("PostgresqlDbname should be overridden by env var, got: %s", cfg.Postgres.PostgresqlDbname)
	}

	if cfg.Redis.RedisAddr != "env-redis-host:6379" {
		t.Errorf("RedisAddr should be overridden by env var, got: %s", cfg.Redis.RedisAddr)
	}

	if cfg.Environment != EnvTest {
		t.Errorf("Environment should be test, got: %v", cfg.Environment)
	}
}

func TestLoadAndValidateConfig_MissingJWTSecret(t *testing.T) {
	envVarsToRestore := []string{"APP_ENV", "JWT_SECRET_KEY", "POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "REDIS_ADDR"}
	for _, envVar := range envVarsToRestore {
		if val, ok := os.LookupEnv(envVar); ok {
			defer os.Setenv(envVar, val)
		} else {
			defer os.Unsetenv(envVar)
		}
		os.Unsetenv(envVar)
	}

	os.Setenv("APP_ENV", "test")

	os.Setenv("POSTGRES_HOST", "localhost")
	os.Setenv("POSTGRES_USER", "postgres")
	os.Setenv("POSTGRES_PASSWORD", "password")
	os.Setenv("POSTGRES_DB", "test_db")
	os.Setenv("REDIS_ADDR", "localhost:6379")

	_, err := LoadAndValidateConfig()
	if err == nil {
		t.Fatal("LoadAndValidateConfig should have returned error for missing JWT_SECRET_KEY")
	}

	if !strings.Contains(err.Error(), "JWT_SECRET_KEY") {
		t.Errorf("error message should mention JWT_SECRET_KEY, got: %v", err)
	}
}

func TestLoadAndValidateConfig_MissingPostgresPassword(t *testing.T) {
	envVarsToRestore := []string{"APP_ENV", "JWT_SECRET_KEY", "POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "REDIS_ADDR"}
	for _, envVar := range envVarsToRestore {
		if val, ok := os.LookupEnv(envVar); ok {
			defer os.Setenv(envVar, val)
		} else {
			defer os.Unsetenv(envVar)
		}
		os.Unsetenv(envVar)
	}

	os.Setenv("APP_ENV", "test")
	os.Setenv("JWT_SECRET_KEY", "test-jwt-secret")
	os.Setenv("POSTGRES_PASSWORD", "")
	os.Setenv("REDIS_ADDR", "localhost:6379")

	_, err := LoadAndValidateConfig()
	if err == nil {
		t.Fatal("LoadAndValidateConfig should have returned error for missing POSTGRES_PASSWORD")
	}

	if !strings.Contains(err.Error(), "POSTGRES_PASSWORD") {
		t.Errorf("error message should mention POSTGRES_PASSWORD, got: %v", err)
	}
}

func TestLoadAndValidateConfig_CORSConfig(t *testing.T) {
	envVarsToRestore := []string{"APP_ENV", "JWT_SECRET_KEY", "POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "REDIS_ADDR"}
	for _, envVar := range envVarsToRestore {
		if val, ok := os.LookupEnv(envVar); ok {
			defer os.Setenv(envVar, val)
		} else {
			defer os.Unsetenv(envVar)
		}
		os.Unsetenv(envVar)
	}

	os.Setenv("APP_ENV", "test")
	os.Setenv("JWT_SECRET_KEY", "test-jwt-secret")
	os.Setenv("POSTGRES_HOST", "localhost")
	os.Setenv("POSTGRES_USER", "postgres")
	os.Setenv("POSTGRES_PASSWORD", "password")
	os.Setenv("POSTGRES_DB", "test_db")
	os.Setenv("REDIS_ADDR", "localhost:6379")

	cfg, err := LoadAndValidateConfig()
	if err != nil {
		t.Fatalf("LoadAndValidateConfig failed: %v", err)
	}

	if len(cfg.CORS.AllowOrigins) == 0 {
		t.Error("CORS AllowOrigins should not be empty")
	}

	foundLocalhost := false
	foundTestExample := false
	for _, origin := range cfg.CORS.AllowOrigins {
		if origin == "http://localhost:3000" {
			foundLocalhost = true
		}
		if origin == "http://test.example.com" {
			foundTestExample = true
		}
	}

	if !foundLocalhost && !foundTestExample {
		t.Errorf("CORS AllowOrigins should contain test environment origins, got: %v", cfg.CORS.AllowOrigins)
	}

	if cfg.CORS.AllowCredentials != true {
		t.Errorf("CORS AllowCredentials should be true, got: %v", cfg.CORS.AllowCredentials)
	}

	if cfg.CORS.MaxAge != 300 {
		t.Errorf("CORS MaxAge should be 300, got: %v", cfg.CORS.MaxAge)
	}

	if len(cfg.CORS.AllowMethods) == 0 {
		t.Error("CORS AllowMethods should not be empty")
	}
}

func TestLoadAndValidateConfig_AllEnvironments(t *testing.T) {
	envVarsToRestore := []string{"APP_ENV", "JWT_SECRET_KEY", "POSTGRES_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "REDIS_ADDR"}
	for _, envVar := range envVarsToRestore {
		if val, ok := os.LookupEnv(envVar); ok {
			defer os.Setenv(envVar, val)
		} else {
			defer os.Unsetenv(envVar)
		}
		os.Unsetenv(envVar)
	}

	tests := []struct {
		name        string
		envValue    string
		expectedEnv Environment
	}{
		{
			name:        "local environment",
			envValue:    "local",
			expectedEnv: EnvLocal,
		},
		{
			name:        "test environment",
			envValue:    "test",
			expectedEnv: EnvTest,
		},
		{
			name:        "production environment",
			envValue:    "production",
			expectedEnv: EnvProduction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("APP_ENV", tt.envValue)
			os.Setenv("JWT_SECRET_KEY", "test-jwt-secret")
			os.Setenv("POSTGRES_HOST", "localhost")
			os.Setenv("POSTGRES_USER", "postgres")
			os.Setenv("POSTGRES_PASSWORD", "password")
			os.Setenv("POSTGRES_DB", "test_db")
			os.Setenv("REDIS_ADDR", "localhost:6379")

			cfg, err := LoadAndValidateConfig()
			if err != nil {
				t.Fatalf("LoadAndValidateConfig failed for %s environment: %v", tt.name, err)
			}

			if cfg.Environment != tt.expectedEnv {
				t.Errorf("Environment should be %v, got: %v", tt.expectedEnv, cfg.Environment)
			}
		})
	}
}
