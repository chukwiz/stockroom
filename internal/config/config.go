package config

import (
	"errors"
	"fmt"
	"os"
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
}

type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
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

	httpConfig := HTTPConfig{
		Addr:              addr,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ShutdownTimeout:   shutdownTimeout,
	}

	errs := errors.Join(appEnvErr, readHeaderTimeoutErr, readTimeoutErr, writeTimeoutErr, idleTimeoutErr, shutdownTimeoutErr)

	if errs != nil {
		return nil, errs
	}

	cfg := Config{
		Env:  appEnv,
		HTTP: httpConfig,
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
