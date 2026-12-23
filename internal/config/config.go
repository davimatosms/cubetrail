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
}

// Load reads flags first and falls back to environment variables, then to defaults.
func Load(args []string, getenv func(string) string, usageOutput io.Writer) (Config, error) {
	port, err := portFromEnv(getenv(portEnvVar))
	if err != nil {
		return Config{}, err
	}

	cfg := Config{Port: port, LogLevel: slog.LevelInfo, OllamaURL: strings.TrimRight(cmp.Or(getenv(ollamaEnvVar), defaultOllamaURL), "/")}
	if address, err := url.Parse(cfg.OllamaURL); err != nil || address.Host == "" || address.Scheme != "http" && address.Scheme != "https" {
		return Config{}, fmt.Errorf("%s inválida: use um endereço como %s", ollamaEnvVar, defaultOllamaURL)
	}
	flags := flag.NewFlagSet("ade", flag.ContinueOnError)
	flags.SetOutput(usageOutput)
	flags.StringVar(&cfg.DataDir, "data-dir", getenv(dataDirEnvVar), "pasta dos dados do CubeTrail")
	flags.IntVar(&cfg.Port, "port", cfg.Port, "porta local do servidor (0 escolhe uma livre)")
	flags.StringVar(&cfg.DevOrigin, "dev-origin", "", "origem extra permitida em desenvolvimento")
	flags.TextVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "nível de log: debug, info, warn ou error")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if flags.NArg() > 0 {
		return Config{}, fmt.Errorf("argumento desconhecido: %q", flags.Arg(0))
	}
	if cfg.Port < 0 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("porta fora do intervalo: %d", cfg.Port)
	}
	if cfg.DataDir == "" {
		if cfg.DataDir, err = defaultDataDir(); err != nil {
			return Config{}, err
		}
	}
	if cfg.DataDir, err = filepath.Abs(cfg.DataDir); err != nil {
		return Config{}, fmt.Errorf("resolver pasta de dados: %w", err)
	}
	return cfg, nil
}

func portFromEnv(value string) (int, error) {
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s inválida: %q", portEnvVar, value)
	}
	return port, nil
}

func defaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Join(errors.New("pasta padrão indisponível, use -data-dir"), err)
	}
	return filepath.Join(base, "CubeTrail"), nil
}
