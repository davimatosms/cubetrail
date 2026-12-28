package updates

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

// publicKey confirms the releases. Its private half is only in the vault of who publishes
// them: see cmd/sign-release. A test build replaces it with -ldflags.
var publicKey = "HBWnSpL0KKZDHdfvakAFhfUmv0ZZCELFsV7fb6+MfBg="

const maxImage = 200 << 20

// Release is a version that the user can download. The signature covers the version too, so
// an old installer cannot pass for a new one.
type Release struct {
	Version   string `json:"version"`
	SHA256    string `json:"sha256,omitempty"`
	Size      int64  `json:"size,omitempty"`
	Signature string `json:"signature,omitempty"`
}

func (r Release) signedText() []byte {
	return fmt.Appendf(nil, "cubetrail-release\n%s\n%s\n%d\n", r.Version, r.SHA256, r.Size)
}

// isTrusted tells whether the holder of the private key published this release.
func (r Release) isTrusted() bool {
	key, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return false
	}
	signature, err := base64.StdEncoding.DecodeString(r.Signature)
	return err == nil && r.Size > 0 && r.Size <= maxImage && ed25519.Verify(key, r.signedText(), signature)
}

// Sign describes and signs the disk image of a version.
func Sign(key ed25519.PrivateKey, version, image string) (Release, error) {
	if !versionFormat.MatchString(version) {
		return Release{}, errors.New("the version must look like 1.2.3")
	}
	file, err := os.Open(image)
	if err != nil {
		return Release{}, err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return Release{}, err
	}
	release := Release{Version: version, SHA256: hex.EncodeToString(hash.Sum(nil)), Size: size}
	release.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, release.signedText()))
	if !release.isTrusted() {
		return Release{}, errors.New("this key does not match the public key in CubeTrail, or the image has a wrong size")
	}
	return release, nil
}
