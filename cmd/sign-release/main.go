// Command sign-release writes the version.json that CubeTrail trusts before it updates itself.
//
//	go run ./cmd/sign-release key                 creates the key once and shows its public half
//	go run ./cmd/sign-release 1.2.3 CubeTrail.dmg shows the signed version.json
//
// The private key stays in the system's vault. Never print it.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/updates"
)

const keyName = "update-signing-key"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	vault := secrets.NewVault("CubeTrail Release")
	if len(args) == 1 && args[0] == "key" {
		key, err := loadKey(vault)
		if errors.Is(err, secrets.ErrNotFound) {
			key, err = createKey(vault)
		}
		if err != nil {
			return err
		}
		fmt.Println(base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)))
		return nil
	}
	if len(args) != 2 {
		return errors.New("usage: sign-release key | sign-release <version> <disk image>")
	}
	key, err := loadKey(vault)
	if err != nil {
		return err
	}
	release, err := updates.Sign(key, args[0], args[1])
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(release)
}

func createKey(vault *secrets.Vault) (ed25519.PrivateKey, error) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	return key, vault.Set(keyName, base64.StdEncoding.EncodeToString(key.Seed()))
}

func loadKey(vault *secrets.Vault) (ed25519.PrivateKey, error) {
	saved, err := vault.Get(keyName)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(saved)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("the saved key is damaged")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
