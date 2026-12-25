package domain

import (
	"strings"
	"testing"
)

func TestHideSecrets(t *testing.T) {
	const secret = "Zx81aB" + "77qwert0099"
	for _, text := range []string{
		`curl -H "Authorization: Bearer ` + secret + `" https://api.example.com`,
		"API_KEY=" + secret + " npm test",
		`deploy --token ` + secret + ` --force`,
		`deploy --token="` + secret + ` with space"`,
		"mysql --password='" + secret + "'",
		`curl -d '{"client_secret": "` + secret + `"}' x`,
		"git clone https://me:" + secret + "@example.com/a.git",
		"echo sk-" + secret,
		"echo ghp_" + secret,
	} {
		if hidden := HideSecrets(text); strings.Contains(hidden, secret[:6]) || !strings.Contains(hidden, hiddenSecret) {
			t.Errorf("%q became %q", text, hidden)
		}
	}
	for _, text := range []string{"npm test", "git status", "go test ./internal/... -run TestX", "https://example.com/a:b"} {
		if hidden := HideSecrets(text); hidden != text {
			t.Errorf("%q became %q", text, hidden)
		}
	}
}
