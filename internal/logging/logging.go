// Package logging builds the structured logger used by the whole server.
package logging

import (
	"io"
	"log/slog"
	"strings"
)

const redactedValue = "[oculto]"

var secretKeyParts = []string{"secret", "password", "authorization", "api_key", "apikey", "cookie", "credential"}

// New returns a JSON logger that hides attributes whose name suggests a secret.
// This is a safety net: callers still must not log secrets.
func New(output io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level, ReplaceAttr: redactSecret}))
}

func redactSecret(_ []string, attr slog.Attr) slog.Attr {
	if isSecretKey(attr.Key) {
		return slog.String(attr.Key, redactedValue)
	}
	return attr
}

func isSecretKey(key string) bool {
	key = strings.ToLower(key)
	// "tokens_in" and similar are usage counters, not secrets.
	if key == "token" || strings.HasSuffix(key, "_token") {
		return true
	}
	for _, part := range secretKeyParts {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}
