package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type LookupFunc func(key string) (string, bool)

var (
	ErrMissingConfig = errors.New("config: missing required value")
	ErrInvalidConfig = errors.New("config: invalid config value")
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

type Config struct {
	Env  string
	HTTP HTTPConfig
	DB   DBConfig
}

type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type DBConfig struct {
	URL                   string
	MaxConns              int32
	MinConns              int32
	MaxConnLifetime       time.Duration
	MaxConnLifetimeJitter time.Duration
	MaxConnIdleTime       time.Duration
	HealthCheckPeriod     time.Duration
	ConnectTimeout        time.Duration
	QueryTimeout          time.Duration
}

func Load() (*Config, error) {
	return LoadFrom(os.LookupEnv)
}

func LoadFrom(lookup LookupFunc) (*Config, error) {
	appEnv, appEnvErr := requireAppEnv(lookup, "APP_ENV")
	addr := stringOr(lookup, "HTTP_ADDR", ":8080")
	readHeaderTimeout, readHeaderTimeoutErr := durationOr(lookup, "HTTP_READ_HEADER_TIMEOUT", 5*time.Second)
	readTimeout, readTimeoutErr := durationOr(lookup, "HTTP_READ_TIMEOUT", 10*time.Second)
	writeTimeout, writeTimeoutErr := durationOr(lookup, "HTTP_WRITE_TIMEOUT", 15*time.Second)
	idleTimeout, idleTimeoutErr := durationOr(lookup, "HTTP_IDLE_TIMEOUT", 60*time.Second)
	shutdownTimeout, shutdownTimeoutErr := durationOr(lookup, "HTTP_SHUTDOWN_TIMEOUT", 10*time.Second)

	dbURL, dbURLErr := requireString(lookup, "DATABASE_URL")
	minConns, minConnsErr := int32Or(lookup, "DB_MIN_CONNS", 2, 0)
	maxConns, maxConnsErr := int32Or(lookup, "DB_MAX_CONNS", 10, 1)

	var connsCheck error
	if maxConnsErr == nil && minConnsErr == nil {
		connsCheck = checkConns("DB_MIN_CONNS", "DB_MAX_CONNS", minConns, maxConns)
	}

	maxConnLifetime, maxConnLifetimeErr := durationOr(lookup, "DB_MAX_CONN_LIFETIME", 1*time.Hour)
	maxConnLifetimeJitter, maxConnLifetimeJitterErr := durationOr(lookup, "DB_MAX_CONN_LIFETIME_JITTER", 5*time.Minute)
	maxConnIdleTime, maxConnIdleTimeErr := durationOr(lookup, "DB_MAX_CONN_IDLE_TIME", 30*time.Minute)
	healthCheckPeriod, healthCheckPeriodErr := durationOr(lookup, "DB_HEALTH_CHECK_PERIOD", 1*time.Minute)
	connectTimeout, connectTimeoutErr := durationOr(lookup, "DB_CONNECT_TIMEOUT", 5*time.Second)
	queryTimeout, queryTimeoutErr := durationOr(lookup, "DB_QUERY_TIMEOUT", 3*time.Second)

	httpConfig := HTTPConfig{
		Addr:              addr,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ShutdownTimeout:   shutdownTimeout,
	}

	dbConfig := DBConfig{
		URL:                   dbURL,
		MaxConns:              maxConns,
		MinConns:              minConns,
		MaxConnLifetime:       maxConnLifetime,
		MaxConnLifetimeJitter: maxConnLifetimeJitter,
		MaxConnIdleTime:       maxConnIdleTime,
		HealthCheckPeriod:     healthCheckPeriod,
		ConnectTimeout:        connectTimeout,
		QueryTimeout:          queryTimeout,
	}

	errs := errors.Join(appEnvErr, readHeaderTimeoutErr, readTimeoutErr, writeTimeoutErr, idleTimeoutErr, shutdownTimeoutErr, dbURLErr, maxConnsErr, minConnsErr, connsCheck, maxConnLifetimeErr, maxConnLifetimeJitterErr, maxConnIdleTimeErr, healthCheckPeriodErr, connectTimeoutErr, queryTimeoutErr)

	if errs != nil {
		return nil, errs
	}

	cfg := Config{
		Env:  appEnv,
		HTTP: httpConfig,
		DB:   dbConfig,
	}
	return &cfg, nil
}

func lookupNonEmpty(lookup LookupFunc, key string) (string, bool) {
	val, ok := lookup(key)
	val = strings.TrimSpace(val)
	return val, ok && val != ""
}

func requireString(lookup LookupFunc, key string) (string, error) {
	val, ok := lookupNonEmpty(lookup, key)

	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissingConfig, key)
	}

	return val, nil
}

func stringOr(lookup LookupFunc, key, def string) string {
	if val, ok := lookupNonEmpty(lookup, key); ok {
		return val
	}

	return def
}

func int32Or(lookup LookupFunc, key string, def, min int32) (int32, error) {
	val, ok := lookupNonEmpty(lookup, key)
	if !ok {
		return def, nil
	}

	n, err := strconv.ParseInt(val, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%w: %s=%q: %w", ErrInvalidConfig, key, val, err)
	}

	if int32(n) < min {
		return 0, fmt.Errorf("%w: %s=%q must be >= %d", ErrInvalidConfig, key, val, min)
	}

	return int32(n), nil
}

func durationOr(lookup LookupFunc, key string, def time.Duration) (time.Duration, error) {
	val, ok := lookupNonEmpty(lookup, key)
	if !ok {
		return def, nil
	}

	duration, err := time.ParseDuration(val)
	if err != nil {
		return 0, fmt.Errorf("%w: %s=%q: %w", ErrInvalidConfig, key, val, err)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%w: %s=%q: must be greater than zero", ErrInvalidConfig, key, val)
	}

	return duration, nil
}

func requireAppEnv(lookup LookupFunc, key string) (string, error) {
	appEnv, err := requireString(lookup, key)
	if err != nil {
		return "", err
	}

	switch appEnv {
	case EnvDevelopment, EnvProduction:
		return appEnv, nil
	default:
		return "", fmt.Errorf("%w: %s=%q: must be %q or %q", ErrInvalidConfig, key, appEnv, EnvDevelopment, EnvProduction)
	}
}

func checkConns(minConnsKey, maxConnsKey string, minConns, maxConns int32) error {
	if minConns > maxConns {
		return fmt.Errorf("%w: %s=%d must be <= %s=%d", ErrInvalidConfig, minConnsKey, minConns, maxConnsKey, maxConns)
	}

	return nil
}
