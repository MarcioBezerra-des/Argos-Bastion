package config

import (
	"log/slog"
	"testing"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestParseDefaults(t *testing.T) {
	cfg, err := parse(env(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != EnvDev {
		t.Errorf("Env = %q, want %q", cfg.Env, EnvDev)
	}
	if cfg.HTTPAddr != "127.0.0.1:8080" {
		t.Errorf("HTTPAddr = %q, want loopback default", cfg.HTTPAddr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want info", cfg.LogLevel)
	}
}

func TestParseValues(t *testing.T) {
	cfg, err := parse(env(map[string]string{
		"ARGOS_ENV":       "demo",
		"ARGOS_HTTP_ADDR": "0.0.0.0:8443",
		"ARGOS_LOG_LEVEL": "debug",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != EnvDemo || cfg.HTTPAddr != "0.0.0.0:8443" || cfg.LogLevel != slog.LevelDebug {
		t.Errorf("got %+v", cfg)
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	cases := map[string]map[string]string{
		"env":   {"ARGOS_ENV": "staging"},
		"addr":  {"ARGOS_HTTP_ADDR": "no-port"},
		"level": {"ARGOS_LOG_LEVEL": "loud"},
	}
	for name, vars := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parse(env(vars)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
