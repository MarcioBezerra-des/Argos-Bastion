// Package config loads and validates the server configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
)

// Environment names the deployment the server runs in.
type Environment string

// Known environments.
const (
	EnvDev  Environment = "dev"
	EnvDemo Environment = "demo"
	EnvProd Environment = "prod"
)

// Config is the validated server configuration.
type Config struct {
	Env      Environment
	HTTPAddr string
	LogLevel slog.Level
}

// Load reads the configuration from environment variables and validates it.
func Load() (Config, error) {
	return parse(os.LookupEnv)
}

func parse(lookup func(string) (string, bool)) (Config, error) {
	get := func(key, def string) string {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return def
	}

	cfg := Config{
		Env:      Environment(get("ARGOS_ENV", string(EnvDev))),
		HTTPAddr: get("ARGOS_HTTP_ADDR", "127.0.0.1:8080"),
	}

	var errs []error

	switch cfg.Env {
	case EnvDev, EnvDemo, EnvProd:
	default:
		errs = append(errs, fmt.Errorf("ARGOS_ENV: unknown environment %q", cfg.Env))
	}

	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		errs = append(errs, fmt.Errorf("ARGOS_HTTP_ADDR: %w", err))
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(get("ARGOS_LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("ARGOS_LOG_LEVEL: %w", err))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
