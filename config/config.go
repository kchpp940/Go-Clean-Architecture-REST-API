package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Environment string

const (
	EnvLocal      Environment = "local"
	EnvTest       Environment = "test"
	EnvProduction Environment = "production"
)

func (e Environment) IsValid() bool {
	switch e {
	case EnvLocal, EnvTest, EnvProduction:
		return true
	default:
		return false
	}
}

func (e Environment) String() string {
	return string(e)
}

type Config struct {
	Environment Environment `mapstructure:"-"`
	Server      ServerConfig
	Postgres    PostgresConfig
	Redis       RedisConfig
	MongoDB     MongoDB
	Cookie      Cookie
	Store       Store
	Session     Session
	Metrics     Metrics
	Logger      Logger
	AWS         AWS
	Jaeger      Jaeger
	CORS        CORSConfig
}

type ServerConfig struct {
	AppVersion        string
	Port              string
	PprofPort         string
	Mode              string
	JwtSecretKey      string
	CookieName        string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	SSL               bool
	CtxDefaultTimeout time.Duration
	CSRF              bool
	Debug             bool
}

type Logger struct {
	Development       bool
	DisableCaller     bool
	DisableStacktrace bool
	Encoding          string
	Level             string
}

type PostgresConfig struct {
	PostgresqlHost     string
	PostgresqlPort     string
	PostgresqlUser     string
	PostgresqlPassword string
	PostgresqlDbname   string
	PostgresqlSSLMode  bool
	PgDriver           string
}

type RedisConfig struct {
	RedisAddr      string
	RedisPassword  string
	RedisDB        string
	RedisDefaultdb string
	MinIdleConns   int
	PoolSize       int
	PoolTimeout    int
	Password       string
	DB             int
}

type MongoDB struct {
	MongoURI string
}

type Cookie struct {
	Name     string
	MaxAge   int
	Secure   bool
	HTTPOnly bool
}

type Session struct {
	Prefix string
	Name   string
	Expire int
}

type Metrics struct {
	URL         string
	ServiceName string
}

type Store struct {
	ImagesFolder string
}

type AWS struct {
	Endpoint       string
	MinioAccessKey string
	MinioSecretKey string
	UseSSL         bool
	MinioEndpoint  string
}

type Jaeger struct {
	Host        string
	ServiceName string
	LogSpans    bool
}

type CORSConfig struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	AllowCredentials bool
	MaxAge           int
}

func GetEnvironment() Environment {
	env := strings.ToLower(os.Getenv("APP_ENV"))
	switch env {
	case "prod", "production":
		return EnvProduction
	case "test", "testing":
		return EnvTest
	case "local", "dev", "development":
		return EnvLocal
	default:
		return EnvLocal
	}
}

func GetConfigPath(env Environment) string {
	configDir := "./config"
	switch env {
	case EnvProduction:
		return fmt.Sprintf("%s/config-production", configDir)
	case EnvTest:
		return fmt.Sprintf("%s/config-test", configDir)
	case EnvLocal:
		fallthrough
	default:
		return fmt.Sprintf("%s/config-local", configDir)
	}
}

func LoadConfig(filename string) (*viper.Viper, error) {
	v := viper.New()

	v.SetConfigName(filename)
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetConfigType("yml")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaultValues(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	if err := bindEnvVars(v); err != nil {
		return nil, err
	}

	return v, nil
}

func setDefaultValues(v *viper.Viper) {
	v.SetDefault("server.appversion", "1.0.0")
	v.SetDefault("server.port", ":5000")
	v.SetDefault("server.pprofport", ":5555")
	v.SetDefault("server.mode", "Development")
	v.SetDefault("server.readtimeout", 5)
	v.SetDefault("server.writetimeout", 5)
	v.SetDefault("server.ssl", false)
	v.SetDefault("server.ctxdefaulttimeout", 12)
	v.SetDefault("server.csrf", true)
	v.SetDefault("server.debug", false)
	v.SetDefault("server.cookiename", "jwt-token")

	v.SetDefault("logger.development", true)
	v.SetDefault("logger.disablecaller", false)
	v.SetDefault("logger.disablestacktrace", false)
	v.SetDefault("logger.encoding", "json")
	v.SetDefault("logger.level", "info")

	v.SetDefault("postgres.postgresqlport", "5432")
	v.SetDefault("postgres.pgdriver", "pgx")
	v.SetDefault("postgres.postgresqlsslmode", false)

	v.SetDefault("redis.redisaddr", "localhost:6379")
	v.SetDefault("redis.redisdb", "0")
	v.SetDefault("redis.redisdefaultdb", "0")
	v.SetDefault("redis.minidleconns", 200)
	v.SetDefault("redis.poolsize", 12000)
	v.SetDefault("redis.pooltimeout", 240)
	v.SetDefault("redis.db", 0)

	v.SetDefault("cookie.name", "jwt-token")
	v.SetDefault("cookie.maxage", 86400)
	v.SetDefault("cookie.secure", false)
	v.SetDefault("cookie.httponly", true)

	v.SetDefault("session.prefix", "api-session")
	v.SetDefault("session.name", "session-id")
	v.SetDefault("session.expire", 3600)

	v.SetDefault("metrics.url", "0.0.0.0:7070")
	v.SetDefault("metrics.servicename", "api")

	v.SetDefault("aws.usessl", false)

	v.SetDefault("jaeger.host", "localhost:6831")
	v.SetDefault("jaeger.servicename", "REST_API")
	v.SetDefault("jaeger.logspans", false)

	v.SetDefault("cors.alloworigins", []string{"*"})
	v.SetDefault("cors.allowmethods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	v.SetDefault("cors.allowheaders", []string{"Origin", "Content-Type", "Accept", "X-Request-ID", "X-CSRF-Token"})
	v.SetDefault("cors.allowcredentials", true)
	v.SetDefault("cors.maxage", 300)
}

func bindEnvVars(v *viper.Viper) error {
	envBindings := map[string]string{
		"server.jwtsecretkey":       "JWT_SECRET_KEY",
		"postgres.postgresqlhost":   "POSTGRES_HOST",
		"postgres.postgresqlport":   "POSTGRES_PORT",
		"postgres.postgresqluser":   "POSTGRES_USER",
		"postgres.postgresqlpassword": "POSTGRES_PASSWORD",
		"postgres.postgresqldbname": "POSTGRES_DB",
		"redis.redisaddr":           "REDIS_ADDR",
		"redis.redispassword":       "REDIS_PASSWORD",
		"redis.password":            "REDIS_PASSWORD",
		"aws.minioaccesskey":        "AWS_ACCESS_KEY_ID",
		"aws.miniosecretkey":        "AWS_SECRET_ACCESS_KEY",
		"mongodb.mongouri":          "MONGO_URI",
	}

	for configKey, envKey := range envBindings {
		if err := v.BindEnv(configKey, envKey); err != nil {
			return fmt.Errorf("failed to bind env %s to %s: %w", envKey, configKey, err)
		}
	}

	return nil
}

func ParseConfig(v *viper.Viper) (*Config, error) {
	var c Config

	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unable to decode into config struct: %w", err)
	}

	return &c, nil
}

func ValidateConfig(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	var missingFields []string

	if cfg.Server.JwtSecretKey == "" {
		missingFields = append(missingFields, "JWT_SECRET_KEY")
	}

	if cfg.Postgres.PostgresqlHost == "" {
		missingFields = append(missingFields, "POSTGRES_HOST")
	}
	if cfg.Postgres.PostgresqlUser == "" {
		missingFields = append(missingFields, "POSTGRES_USER")
	}
	if cfg.Postgres.PostgresqlPassword == "" {
		missingFields = append(missingFields, "POSTGRES_PASSWORD")
	}
	if cfg.Postgres.PostgresqlDbname == "" {
		missingFields = append(missingFields, "POSTGRES_DB")
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missingFields, ", "))
	}

	if !cfg.Environment.IsValid() {
		return fmt.Errorf("invalid environment: %s", cfg.Environment)
	}

	return nil
}

func LoadAndValidateConfig() (*Config, error) {
	env := GetEnvironment()
	configPath := GetConfigPath(env)

	v, err := LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	cfg, err := ParseConfig(v)
	if err != nil {
		return nil, err
	}

	cfg.Environment = env

	if err := ValidateConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
