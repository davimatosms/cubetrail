package git

import "testing"

func TestHideCredentials(t *testing.T) {
	for text, want := range map[string]string{
		"fatal: https://eu:segredo@exemplo.com/a.git falhou": "fatal: https://exemplo.com/a.git falhou",
		"https://exemplo.com/a@b":                            "https://exemplo.com/a@b",
		"git@exemplo.com:a/b.git":                            "git@exemplo.com:a/b.git",
	} {
		if got := HideCredentials(text); got != want {
			t.Errorf("got %s", got)
		}
	}
}
