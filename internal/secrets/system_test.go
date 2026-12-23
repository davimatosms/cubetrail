//go:build systemvault

package secrets

import "testing"

// Uses the real vault of the computer: go test -tags systemvault ./internal/secrets
func TestSystemVault(t *testing.T) { checkVault(t, NewVault("CubeTrail Teste")) }
