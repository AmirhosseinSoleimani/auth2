package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type HTTP struct {
	Addr                string `envconfig:"HTTP_ADDR" default:":8081"`
	ReadTimeoutSeconds  int    `envconfig:"HTTP_READ_TIMEOUT" default:"15"`
	WriteTimeoutSeconds int    `envconfig:"HTTP_WRITE_TIMEOUT" default:"15"`
	IdleTimeoutSeconds  int    `envconfig:"HTTP_IDLE_TIMEOUT" default:"60"`
}

type DB struct {
	DSN string `envconfig:"DB_DSN" required:"true"`
}

type Auth struct {
	JWTSecret            string `envconfig:"AUTH_JWT_SECRET" required:"true"`
	AccessTokenTTLMinute int    `envconfig:"AUTH_ACCESS_TTL_MIN" default:"30"`
	RefreshTokenTTLHour  int    `envconfig:"AUTH_REFRESH_TTL_HOUR" default:"720"`
}

type Config struct {
	Env  string `envconfig:"APP_ENV" default:"dev"`
	HTTP HTTP
	DB   DB
	Auth Auth
}

func Load() (Config, error) {
	var c Config
	if err := PrepareDBDSNFromEnv(); err != nil {
		return c, err
	}
	err := envconfig.Process("", &c)
	return c, err
}

func (h HTTP) ReadTimeout() time.Duration {
	return time.Duration(h.ReadTimeoutSeconds) * time.Second
}

func (h HTTP) WriteTimeout() time.Duration {
	return time.Duration(h.WriteTimeoutSeconds) * time.Second
}

func (h HTTP) IdleTimeout() time.Duration {
	return time.Duration(h.IdleTimeoutSeconds) * time.Second
}

func PrepareDBDSNFromEnv() error {
	_ = godotenv.Load()
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	ssl := os.Getenv("DB_SSLMODE")
	if ssl == "" {
		ssl = "disable"
	}
	if host == "" || port == "" || user == "" || pass == "" || name == "" {
		return fmt.Errorf("missing DB connection envs (DB_HOST/DB_PORT/DB_USER/DB_PASS/DB_NAME)")
	}
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		user,
		pass,
		name,
		ssl,
	)
	if err := os.Setenv("DB_DSN", dsn); err != nil {
		return fmt.Errorf("set DB_DSN env failed: %v", err)
	}

	return nil
}
