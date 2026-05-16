package config

import (
	"errors"
	"fmt"
	"math"
	"net"
	"strconv"
	"time"

	wbfconfig "github.com/wb-go/wbf/config"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Postgres PostgresConfig
	JWT      JWTConfig
	Logger   LoggerConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type ServerConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DB              string
	MaxPoolSize     int32
	MaxConnAttempts int
	BaseRetryDelay  time.Duration
	MaxRetryDelay   time.Duration
}

func (p PostgresConfig) DSN() string {
	host := net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable", p.User, p.Password, host, p.DB)
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
	Issuer string
}

type LoggerConfig struct {
	Level  string
	Engine string
}

func Load(configPath, envPath string) (*Config, error) {
	c := wbfconfig.New()
	if envPath != "" {
		if err := c.LoadEnvFiles(envPath); err != nil {
			// .env is optional in containerized envs where vars come from system env
			if !errors.Is(err, wbfconfig.ErrLoadEnvFile) {
				return nil, fmt.Errorf("load env file: %w", err)
			}
		}
	}
	if err := c.LoadConfigFiles(configPath); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	c.EnableEnv("")

	cfg := &Config{
		App: AppConfig{
			Name: c.GetString("app.name"),
			Env:  c.GetString("app.env"),
		},
		Server: ServerConfig{
			Host:            c.GetString("server.host"),
			Port:            c.GetInt("server.port"),
			ReadTimeout:     c.GetDuration("server.read_timeout"),
			WriteTimeout:    c.GetDuration("server.write_timeout"),
			IdleTimeout:     c.GetDuration("server.idle_timeout"),
			ShutdownTimeout: c.GetDuration("server.shutdown_timeout"),
		},
		Postgres: PostgresConfig{
			Host:            c.GetString("postgres.host"),
			Port:            c.GetInt("postgres.port"),
			User:            c.GetString("postgres.user"),
			Password:        c.GetString("postgres.password"),
			DB:              c.GetString("postgres.db"),
			MaxPoolSize:     safeInt32(c.GetInt("postgres.max_pool_size")),
			MaxConnAttempts: c.GetInt("postgres.max_conn_attempts"),
			BaseRetryDelay:  c.GetDuration("postgres.base_retry_delay"),
			MaxRetryDelay:   c.GetDuration("postgres.max_retry_delay"),
		},
		JWT: JWTConfig{
			Secret: c.GetString("jwt_secret"),
			TTL:    c.GetDuration("jwt.ttl"),
			Issuer: c.GetString("jwt.issuer"),
		},
		Logger: LoggerConfig{
			Level:  c.GetString("logger.level"),
			Engine: c.GetString("logger.engine"),
		},
	}

	if cfg.JWT.Secret == "" {
		return nil, errors.New("jwt secret is required")
	}
	if cfg.Postgres.User == "" || cfg.Postgres.DB == "" {
		return nil, errors.New("postgres credentials required")
	}
	return cfg, nil
}

func safeInt32(v int) int32 {
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	if v < math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}
