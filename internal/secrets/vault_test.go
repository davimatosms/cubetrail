package secrets

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func checkVault(t *testing.T, vault *Vault) {
	t.Helper()
	const secret = "sk-ção \"aspas\" $HOME `x` \\ fim"
	t.Cleanup(func() { _ = vault.Delete("teste") })
	for _, value := range []string{"primeiro", secret} {
		if err := vault.Set("teste", value); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := vault.Get("teste"); err != nil || got != secret {
		t.Fatalf("got %q, %v", got, err)
	}
	for range 2 {
		if err := vault.Delete("teste"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := vault.Get("teste"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := vault.Set("teste", " "); err == nil {
		t.Fatal("blank secret accepted")
	}
}

func TestVault(t *testing.T) {
	keyring.MockInit()
	checkVault(t, NewVault("CubeTrail"))
}

func TestHintNeverRevealsShortSecrets(t *testing.T) {
	if got := Hint("sk-1234567890abcdef"); got != "cdef" {
		t.Errorf("got %q", got)
	}
	if got := Hint("curta"); got != "" {
		t.Errorf("got %q", got)
	}
}
