// Package config reads the startup options of the server.
package config

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultPort   = 4823
	dataDirEnvVar = "CUBETRAIL_DATA_DIR"
	portEnvVar    = "CUBETRAIL_PORT"
	ollamaEnvVar  = "CUBETRAIL_OLLAMA_URL"

	defaultOllamaURL = "http://127.0.0.1:11434"
)

// Config holds what must be known before the database is open.
// Everything the user can change in the app lives in the database instead.
type Config struct {
	DataDir  string
	Port     int
	LogLevel slog.Level
	// DevOrigin lets the Vite development server call the API, as in "http://localhost:5173".
	DevOrigin string
	// OllamaURL is for who runs Ollama on another port.
	OllamaURL string
	// StopWithInput ends the server when its input closes, which happens when the Mac app dies.
	StopWithInput bool
}

// Load reads flags first and falls back to environment variables, then to defaults.
func Load(args []string, getenv func(string) string, usageOutput io.Writer) (Config, error) {
	port, err := portFromEnv(getenv(portEnvVar))
	if err != nil {
		return Config{}, err
	}

	cfg := Config{Port: port, LogLevel: slog.LevelInfo, OllamaURL: strings.TrimRight(cmp.Or(getenv(ollamaEnvVar), defaultOllamaURL), "/")}
	if address, err := url.Parse(cfg.OllamaURL); err != nil || address.Host == "" || address.Scheme != "http" && address.Scheme != "https" {
		return Config{}, fmt.Errorf("invalid %s: use an address like %s", ollamaEnvVar, defaultOllamaURL)
	}
	flags := flag.NewFlagSet("ade", flag.ContinueOnError)
	flags.SetOutput(usageOutput)
	flags.StringVar(&cfg.DataDir, "data-dir", getenv(dataDirEnvVar), "CubeTrail data folder")
	flags.IntVar(&cfg.Port, "port", cfg.Port, "local server port (0 picks a free one)")
	flags.StringVar(&cfg.DevOrigin, "dev-origin", "", "extra origin allowed in development")
	flags.BoolVar(&cfg.StopWithInput, "stop-with-input", false, "stop when the standard input closes")
	flags.TextVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level: debug, info, warn or error")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if flags.NArg() > 0 {
		return Config{}, fmt.Errorf("unknown argument: %q", flags.Arg(0))
	}
	if cfg.Port < 0 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("port out of range: %d", cfg.Port)
	}
	if cfg.DataDir == "" {
		if cfg.DataDir, err = defaultDataDir(); err != nil {
			return Config{}, err
		}
	}
	if cfg.DataDir, err = filepath.Abs(cfg.DataDir); err != nil {
		return Config{}, fmt.Errorf("resolve data folder: %w", err)
	}
	return cfg, nil
}

func portFromEnv(value string) (int, error) {
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %q", portEnvVar, value)
	}
	return port, nil
}

func defaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Join(errors.New("default folder unavailable, use -data-dir"), err)
	}
	return filepath.Join(base, "CubeTrail"), nil
}
