package oauth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	clockTolerance = time.Minute
	minKeyBits     = 2048
)

var errInvalidIDToken = errors.New("a identidade recebida no login não é válida")

// Identity is who signed in.
type Identity struct {
	Subject string
	Email   string
}

// IDTokenCheck is what an ID token must match.
type IDTokenCheck struct {
	KeysURL  string
	Issuer   string
	ClientID string
	Nonce    string
}

// VerifyIDToken checks the signature with the published keys, and then the claims.
func VerifyIDToken(ctx context.Context, client *http.Client, token string, check IDTokenCheck) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, errInvalidIDToken
	}
	var header struct {
		Algorithm string `json:"alg"`
		KeyID     string `json:"kid"`
	}
	var claims struct {
		Issuer   string   `json:"iss"`
		Subject  string   `json:"sub"`
		Audience audience `json:"aud"`
		Expires  int64    `json:"exp"`
		Nonce    string   `json:"nonce"`
		Email    string   `json:"email"`
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || decodePart(parts[0], &header) != nil || decodePart(parts[1], &claims) != nil || header.Algorithm != "RS256" {
		return Identity{}, errInvalidIDToken
	}
	key, err := findKey(ctx, client, check.KeysURL, header.KeyID)
	if err != nil {
		return Identity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return Identity{}, errInvalidIDToken
	}
	expired := time.Now().After(time.Unix(claims.Expires, 0).Add(clockTolerance))
	if claims.Issuer != check.Issuer || !slices.Contains(claims.Audience, check.ClientID) || claims.Nonce != check.Nonce || claims.Subject == "" || expired {
		return Identity{}, errInvalidIDToken
	}
	return Identity{Subject: claims.Subject, Email: claims.Email}, nil
}

// audience is a text or a list of texts.
type audience []string

func (a *audience) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*a = audience{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(a))
}

func decodePart(part string, target any) error {
	content, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(content, target)
}

func findKey(ctx context.Context, client *http.Client, address, keyID string) (*rsa.PublicKey, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("buscar as chaves do login: %w", err)
	}
	defer response.Body.Close()
	body, err := readLimited(response.Body)
	if err != nil || response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("buscar as chaves do login: resposta %d", response.StatusCode)
	}
	var set struct {
		Keys []struct {
			Type     string `json:"kty"`
			ID       string `json:"kid"`
			Modulus  string `json:"n"`
			Exponent string `json:"e"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(body, &set); err != nil {
		return nil, fmt.Errorf("buscar as chaves do login: %w", err)
	}
	for _, key := range set.Keys {
		if key.Type != "RSA" || key.ID != keyID {
			continue
		}
		modulus, modulusErr := base64.RawURLEncoding.DecodeString(key.Modulus)
		exponent, exponentErr := base64.RawURLEncoding.DecodeString(key.Exponent)
		public := &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(new(big.Int).SetBytes(exponent).Int64())}
		if modulusErr != nil || exponentErr != nil || len(exponent) > 4 || public.N.BitLen() < minKeyBits {
			return nil, errInvalidIDToken
		}
		return public, nil
	}
	return nil, errInvalidIDToken
}
