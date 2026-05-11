package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetConfigPath_EnvironmentSelection(t *testing.T) {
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
			result := GetConfigPath(tt.env)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestLoadConfig_EnvironmentFiles(t *testing.T) {
	tests := []struct {
		name           string
		configName     string
		wantAppVersion string
		wantMode       string
	}{
		{
			name:           "local config file",
			configName:     "config-local",
			wantAppVersion: "1.0.0",
			wantMode:       "Development",
		},
		{
			name:           "test config file",
			configName:     "config-test",
			wantAppVersion: "1.0.0",
			wantMode:       "Test",
		},
		{
			name:           "production config file",
			configName:     "config-production",
			wantAppVersion: "1.0.0",
			wantMode:       "Production",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := LoadConfig(tt.configName)
			require.NoError(t, err)
			require.NotNil(t, v)

			appVersion := v.GetString("server.appversion")
			mode := v.GetString("server.mode")

			require.Equal(t, tt.wantAppVersion, appVersion)
			require.Equal(t, tt.wantMode, mode)
		})
	}
}

func changeToProjectRoot(t *testing.T) func() {
	wd, err := os.Getwd()
	require.NoError(t, err)

	projectRoot := filepath.Dir(wd)
	err = os.Chdir(projectRoot)
	require.NoError(t, err)

	return func() {
		os.Chdir(wd)
	}
}

func TestLoadAndValidateConfig_EnvironmentFileSelection(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		wantEnv      Environment
		wantMode     string
		setupEnvVars func()
	}{
		{
			name:     "local environment uses local config",
			envValue: "local",
			wantEnv:  EnvLocal,
			wantMode: "Development",
			setupEnvVars: func() {
				os.Setenv("JWT_SECRET_KEY", "test-jwt-secret-12345")
				os.Setenv("POSTGRES_HOST", "localhost")
				os.Setenv("POSTGRES_USER", "postgres")
				os.Setenv("POSTGRES_PASSWORD", "password")
				os.Setenv("POSTGRES_DB", "auth_db")
			},
		},
		{
			name:     "test environment uses test config",
			envValue: "test",
			wantEnv:  EnvTest,
			wantMode: "Test",
			setupEnvVars: func() {
				os.Setenv("JWT_SECRET_KEY", "test-jwt-secret-12345")
				os.Setenv("POSTGRES_HOST", "localhost")
				os.Setenv("POSTGRES_USER", "postgres")
				os.Setenv("POSTGRES_PASSWORD", "password")
				os.Setenv("POSTGRES_DB", "auth_db_test")
			},
		},
		{
			name:     "production environment uses production config",
			envValue: "production",
			wantEnv:  EnvProduction,
			wantMode: "Production",
			setupEnvVars: func() {
				os.Setenv("JWT_SECRET_KEY", "prod-jwt-secret-123456789")
				os.Setenv("POSTGRES_HOST", "postgresql")
				os.Setenv("POSTGRES_USER", "postgres")
				os.Setenv("POSTGRES_PASSWORD", "prodpassword")
				os.Setenv("POSTGRES_DB", "auth_db")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanup := changeToProjectRoot(t)
			defer cleanup()

			os.Unsetenv("APP_ENV")
			os.Unsetenv("JWT_SECRET_KEY")
			os.Unsetenv("POSTGRES_HOST")
			os.Unsetenv("POSTGRES_USER")
			os.Unsetenv("POSTGRES_PASSWORD")
			os.Unsetenv("POSTGRES_DB")
			defer func() {
				os.Unsetenv("APP_ENV")
				os.Unsetenv("JWT_SECRET_KEY")
				os.Unsetenv("POSTGRES_HOST")
				os.Unsetenv("POSTGRES_USER")
				os.Unsetenv("POSTGRES_PASSWORD")
				os.Unsetenv("POSTGRES_DB")
			}()

			os.Setenv("APP_ENV", tt.envValue)
			tt.setupEnvVars()

			cfg, err := LoadAndValidateConfig()
			require.NoError(t, err)
			require.NotNil(t, cfg)

			require.Equal(t, tt.wantEnv, cfg.Environment)
			require.Equal(t, tt.wantMode, cfg.Server.Mode)
		})
	}
}

func TestLoadConfig_EnvironmentVariableOverride(t *testing.T) {
	os.Unsetenv("JWT_SECRET_KEY")
	os.Unsetenv("POSTGRES_HOST")
	os.Unsetenv("POSTGRES_PASSWORD")
	os.Unsetenv("REDIS_ADDR")
	os.Unsetenv("AWS_ACCESS_KEY_ID")
	os.Unsetenv("AWS_SECRET_ACCESS_KEY")
	defer func() {
		os.Unsetenv("JWT_SECRET_KEY")
		os.Unsetenv("POSTGRES_HOST")
		os.Unsetenv("POSTGRES_PASSWORD")
		os.Unsetenv("REDIS_ADDR")
		os.Unsetenv("AWS_ACCESS_KEY_ID")
		os.Unsetenv("AWS_SECRET_ACCESS_KEY")
	}()

	os.Setenv("JWT_SECRET_KEY", "env-override-secret-98765")
	os.Setenv("POSTGRES_HOST", "env-override-host")
	os.Setenv("POSTGRES_PASSWORD", "env-override-pass")
	os.Setenv("REDIS_ADDR", "env-redis:6379")
	os.Setenv("AWS_ACCESS_KEY_ID", "env-aws-key")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "env-aws-secret")

	v, err := LoadConfig("config-local")
	require.NoError(t, err)

	cfg, err := ParseConfig(v)
	require.NoError(t, err)

	require.Equal(t, "env-override-secret-98765", cfg.Server.JwtSecretKey)
	require.Equal(t, "env-override-host", cfg.Postgres.PostgresqlHost)
	require.Equal(t, "env-override-pass", cfg.Postgres.PostgresqlPassword)
	require.Equal(t, "env-redis:6379", cfg.Redis.RedisAddr)
	require.Equal(t, "env-aws-key", cfg.AWS.MinioAccessKey)
	require.Equal(t, "env-aws-secret", cfg.AWS.MinioSecretKey)
}

func TestRedisConfig_UsesDefaultWhenNotSet(t *testing.T) {
	os.Unsetenv("REDIS_ADDR")
	defer os.Unsetenv("REDIS_ADDR")

	v, err := LoadConfig("config-local")
	require.NoError(t, err)

	cfg, err := ParseConfig(v)
	require.NoError(t, err)

	require.Equal(t, "localhost:6379", cfg.Redis.RedisAddr)
}

func TestRedisConfig_CanBeOverriddenByEnvVar(t *testing.T) {
	os.Unsetenv("REDIS_ADDR")
	defer os.Unsetenv("REDIS_ADDR")

	os.Setenv("REDIS_ADDR", "custom-redis-host:6380")

	v, err := LoadConfig("config-local")
	require.NoError(t, err)

	cfg, err := ParseConfig(v)
	require.NoError(t, err)

	require.Equal(t, "custom-redis-host:6380", cfg.Redis.RedisAddr)
}

func TestValidateConfig_MissingJWTSecret(t *testing.T) {
	cfg := &Config{
		Environment: EnvLocal,
		Server:      ServerConfig{JwtSecretKey: ""},
		Postgres: PostgresConfig{
			PostgresqlHost:     "localhost",
			PostgresqlUser:     "user",
			PostgresqlPassword: "pass",
			PostgresqlDbname:   "db",
		},
	}

	err := ValidateConfig(cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "JWT_SECRET_KEY")
}

func TestValidateConfig_MissingPostgresFields(t *testing.T) {
	tests := []struct {
		name        string
		postgresCfg PostgresConfig
		wantMissing []string
	}{
		{
			name: "missing host",
			postgresCfg: PostgresConfig{
				PostgresqlUser:     "user",
				PostgresqlPassword: "pass",
				PostgresqlDbname:   "db",
			},
			wantMissing: []string{"POSTGRES_HOST"},
		},
		{
			name: "missing user",
			postgresCfg: PostgresConfig{
				PostgresqlHost:     "localhost",
				PostgresqlPassword: "pass",
				PostgresqlDbname:   "db",
			},
			wantMissing: []string{"POSTGRES_USER"},
		},
		{
			name: "missing password",
			postgresCfg: PostgresConfig{
				PostgresqlHost:   "localhost",
				PostgresqlUser:   "user",
				PostgresqlDbname: "db",
			},
			wantMissing: []string{"POSTGRES_PASSWORD"},
		},
		{
			name: "missing db name",
			postgresCfg: PostgresConfig{
				PostgresqlHost:     "localhost",
				PostgresqlUser:     "user",
				PostgresqlPassword: "pass",
			},
			wantMissing: []string{"POSTGRES_DB"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Environment: EnvLocal,
				Server:      ServerConfig{JwtSecretKey: "test-secret"},
				Postgres:    tt.postgresCfg,
			}

			err := ValidateConfig(cfg)
			require.Error(t, err)

			errStr := err.Error()
			for _, field := range tt.wantMissing {
				require.Contains(t, errStr, field, "error should mention %q", field)
			}
		})
	}
}

func TestLoadAndValidateConfig_MissingRequiredEnvVars(t *testing.T) {
	cleanup := changeToProjectRoot(t)
	defer cleanup()

	os.Unsetenv("APP_ENV")
	os.Unsetenv("JWT_SECRET_KEY")
	os.Unsetenv("POSTGRES_HOST")
	os.Unsetenv("POSTGRES_USER")
	os.Unsetenv("POSTGRES_PASSWORD")
	os.Unsetenv("POSTGRES_DB")
	defer func() {
		os.Unsetenv("APP_ENV")
		os.Unsetenv("JWT_SECRET_KEY")
		os.Unsetenv("POSTGRES_HOST")
		os.Unsetenv("POSTGRES_USER")
		os.Unsetenv("POSTGRES_PASSWORD")
		os.Unsetenv("POSTGRES_DB")
	}()

	os.Setenv("APP_ENV", "local")

	cfg, err := LoadAndValidateConfig()
	require.Error(t, err)
	require.Nil(t, cfg)

	errStr := err.Error()
	require.Contains(t, errStr, "missing required configuration")
}

func TestLoadAndValidateConfig_PreventsSilentStartupWithMissingConfig(t *testing.T) {
	cleanup := changeToProjectRoot(t)
	defer cleanup()

	os.Unsetenv("APP_ENV")
	os.Unsetenv("JWT_SECRET_KEY")
	os.Unsetenv("POSTGRES_HOST")
	os.Unsetenv("POSTGRES_USER")
	os.Unsetenv("POSTGRES_PASSWORD")
	os.Unsetenv("POSTGRES_DB")
	defer func() {
		os.Unsetenv("APP_ENV")
		os.Unsetenv("JWT_SECRET_KEY")
		os.Unsetenv("POSTGRES_HOST")
		os.Unsetenv("POSTGRES_USER")
		os.Unsetenv("POSTGRES_PASSWORD")
		os.Unsetenv("POSTGRES_DB")
	}()

	os.Setenv("APP_ENV", "production")

	cfg, err := LoadAndValidateConfig()

	require.Error(t, err, "LoadAndValidateConfig should return error when critical config is missing")
	require.Nil(t, cfg, "Config should be nil when validation fails")

	require.Contains(t, strings.ToLower(err.Error()), "missing", "Error message should indicate missing configuration")
}

func TestCORSConfig_LoadedFromConfigFile(t *testing.T) {
	tests := []struct {
		name             string
		configName       string
		wantAllowOrigins []string
		wantMaxAge       int
	}{
		{
			name:             "local config CORS",
			configName:       "config-local",
			wantAllowOrigins: []string{"http://localhost:3000", "http://127.0.0.1:3000"},
			wantMaxAge:       300,
		},
		{
			name:             "test config CORS",
			configName:       "config-test",
			wantAllowOrigins: []string{"http://localhost:3000", "http://test.example.com"},
			wantMaxAge:       300,
		},
		{
			name:             "production config CORS",
			configName:       "config-production",
			wantAllowOrigins: []string{"https://yourdomain.com", "https://www.yourdomain.com", "https://api.yourdomain.com"},
			wantMaxAge:       86400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := LoadConfig(tt.configName)
			require.NoError(t, err)

			cfg, err := ParseConfig(v)
			require.NoError(t, err)

			require.Equal(t, tt.wantAllowOrigins, cfg.CORS.AllowOrigins)
			require.Equal(t, tt.wantMaxAge, cfg.CORS.MaxAge)
			require.NotEmpty(t, cfg.CORS.AllowMethods)
			require.NotEmpty(t, cfg.CORS.AllowHeaders)
		})
	}
}

func TestCORSConfig_ContainsRequiredMethodsAndHeaders(t *testing.T) {
	v, err := LoadConfig("config-local")
	require.NoError(t, err)

	cfg, err := ParseConfig(v)
	require.NoError(t, err)

	require.Contains(t, cfg.CORS.AllowMethods, "GET")
	require.Contains(t, cfg.CORS.AllowMethods, "POST")
	require.Contains(t, cfg.CORS.AllowMethods, "OPTIONS")

	require.Contains(t, cfg.CORS.AllowHeaders, "Origin")
	require.Contains(t, cfg.CORS.AllowHeaders, "Content-Type")
	require.True(t, cfg.CORS.AllowCredentials)
}

func TestEnvironment_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		env      Environment
		expected bool
	}{
		{"local is valid", EnvLocal, true},
		{"test is valid", EnvTest, true},
		{"production is valid", EnvProduction, true},
		{"empty string is invalid", Environment(""), false},
		{"invalid env string", Environment("staging"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.env.IsValid()
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateConfig_InvalidEnvironment(t *testing.T) {
	cfg := &Config{
		Environment: Environment("invalid"),
		Server:      ServerConfig{JwtSecretKey: "secret"},
		Postgres: PostgresConfig{
			PostgresqlHost:     "localhost",
			PostgresqlUser:     "user",
			PostgresqlPassword: "pass",
			PostgresqlDbname:   "db",
		},
	}

	err := ValidateConfig(cfg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid environment")
}

func TestUtilsPackage_DoesNotContainGetConfigPath(t *testing.T) {
	utilsFiles, err := filepath.Glob(filepath.Join("..", "pkg", "utils", "*.go"))
	require.NoError(t, err)

	for _, file := range utilsFiles {
		content, err := os.ReadFile(file)
		require.NoError(t, err)

		contentStr := string(content)
		require.NotContains(t, contentStr, "func GetConfigPath",
			"pkg/utils should not contain GetConfigPath function, found in %s", file)
	}
}
