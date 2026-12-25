package config

import (
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

func TestLoadPrefersFlagsOverEnvironment(t *testing.T) {
	env := map[string]string{portEnvVar: "5000", dataDirEnvVar: "/from-env"}
	getenv := func(key string) string { return env[key] }

	cfg, err := Load([]string{"-port", "6000", "-log-level", "debug"}, getenv, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	dataDir, err := filepath.Abs("/from-env") // Windows adds the drive.
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{DataDir: dataDir, Port: 6000, LogLevel: slog.LevelDebug, OllamaURL: defaultOllamaURL}); cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadUsesAbsoluteDefaultDataDir(t *testing.T) {
	cfg, err := Load(nil, func(string) string { return "" }, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(cfg.DataDir) || filepath.Base(cfg.DataDir) != "CubeTrail" || cfg.Port != defaultPort {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRejectsInvalidInput(t *testing.T) {
	noEnv := func(string) string { return "" }
	cases := map[string]struct {
		args   []string
		getenv func(string) string
	}{
		"ollama address":    {nil, func(name string) string { return map[string]string{ollamaEnvVar: "localhost:1"}[name] }},
		"port out of range": {[]string{"-port", "70000"}, noEnv},
		"extra argument":    {[]string{"serve"}, noEnv},
		"unknown log level": {[]string{"-log-level", "loud"}, noEnv},
		"port in env":       {nil, func(string) string { return "abc" }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(tc.args, tc.getenv, io.Discard); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
