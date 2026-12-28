package domain

import (
	"strings"
	"testing"
)

func TestHideDocumentSecrets(t *testing.T) {
	const secret = "Zx81aB" + "77qwert0099"
	for _, text := range []string{
		"API_KEY=" + secret,
		"- password: " + secret,
		"- **Password:** " + secret,
		"- `api_key`: `" + secret + "`",
		"A senha: " + secret,
		`{"client_secret": "` + secret + `"}`,
		"deploy --token " + secret + " --force",
		"Authorization: Bearer " + secret,
		"token: Bearer " + secret,
		"Authorization: Basic " + secret + "==",
		"git clone https://me:" + secret + "@example.com/a.git",
		"use sk-" + secret,
		"-----BEGIN PRIVATE KEY-----\n" + secret + "\n-----END PRIVATE KEY-----",
	} {
		hidden, count := HideDocumentSecrets(text)
		if strings.Contains(hidden, secret[:6]) || count != 1 {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
		if again, count := HideDocumentSecrets(hidden); again != hidden || count != 1 {
			t.Errorf("%q changed again to %q, with %d hidden", hidden, again, count)
		}
	}
	for _, text := range []string{
		"The token limit is 8 steps.", "Basic knowledge of Go.", "The bearer authentication is ready.",
		"### Token:\n- counts the usage", "deploy --token --force", "https://example.com/a:b", "password reset works",
	} {
		if hidden, count := HideDocumentSecrets(text); hidden != text || count != 0 {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
	}
}
