// Package secrets keeps credentials in the operating system's vault: Keychain on macOS and
// Secret Service on Linux. Credentials must never reach the database, logs or events.
package secrets

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	hintLength = 4
	// minHintedLength avoids showing a large part of a short secret.
	minHintedLength = 16
)

// ErrNotFound means there is no secret with that name.
var ErrNotFound = errors.New("credencial não encontrada")

// Vault stores named secrets of one application.
type Vault struct{ service string }

// NewVault returns the vault of a service name, which the user sees in the system's
// password manager.
func NewVault(service string) *Vault { return &Vault{service: service} }

// Set saves or replaces a secret.
func (v *Vault) Set(name, secret string) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("a credencial está vazia")
	}
	if err := keyring.Set(v.service, name, secret); err != nil {
		return vaultError("salvar", err)
	}
	return nil
}

// Get returns a secret, or ErrNotFound.
func (v *Vault) Get(name string) (string, error) {
	secret, err := keyring.Get(v.service, name)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", vaultError("ler", err)
	}
	return secret, nil
}

// Delete removes a secret. Removing one that does not exist is not an error.
func (v *Vault) Delete(name string) error {
	if err := keyring.Delete(v.service, name); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return vaultError("remover", err)
	}
	return nil
}

// Hint returns the last characters of a secret, enough for the user to recognize it.
func Hint(secret string) string {
	if len(secret) < minHintedLength {
		return ""
	}
	return secret[len(secret)-hintLength:]
}

func vaultError(action string, err error) error {
	return fmt.Errorf("%s credencial no cofre do sistema: %w", action, err)
}
