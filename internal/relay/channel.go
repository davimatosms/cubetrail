package relay

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// KeySize is the size of the secret that the computer and a phone share.
	KeySize = 32

	publicKeySize   = 65
	channelInfo     = "cubetrail phone v1"
	maxChunk        = 512 << 10
	maxPhoneMessage = 1 << 20
)

// Channel encrypts what goes between the computer and one phone. The relay only sees sealed
// frames, and cannot repeat, drop or reorder them without breaking the channel.
//
// The keys come from a new key pair on each side, mixed with the secret of the phone. The secret
// proves who is on the other side, and the key pairs keep old conversations closed if it leaks.
type Channel struct {
	seal, open       cipher.AEAD
	sealed, unsealed uint64
	partial          []byte
}

// SplitHello separates the first message of a phone: its id, and then its public key.
func SplitHello(hello []byte) (phoneID string, publicKey []byte, err error) {
	if len(hello) <= publicKeySize || len(hello) > publicKeySize+64 {
		return "", nil, errors.New("the first message of the phone is not valid")
	}
	split := len(hello) - publicKeySize
	return string(hello[:split]), hello[split:], nil
}

// Accept answers the first message of a phone. The phone proves that it has the secret with
// the first frame that opens.
func Accept(hello, secret []byte) (*Channel, []byte, error) {
	_, phoneKey, err := SplitHello(hello)
	if err != nil {
		return nil, nil, err
	}
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("create key: %w", err)
	}
	reply := private.PublicKey().Bytes()
	fromPhone, fromComputer, err := deriveKeys(private, phoneKey, secret, hello, reply)
	if err != nil {
		return nil, nil, err
	}
	return &Channel{seal: fromComputer, open: fromPhone}, reply, nil
}

func deriveKeys(private *ecdh.PrivateKey, otherKey, secret, hello, reply []byte) (fromPhone, fromComputer cipher.AEAD, err error) {
	if len(secret) != KeySize {
		return nil, nil, errors.New("the secret of the phone has the wrong size")
	}
	other, err := ecdh.P256().NewPublicKey(otherKey)
	if err != nil {
		return nil, nil, fmt.Errorf("read public key: %w", err)
	}
	shared, err := private.ECDH(other)
	if err != nil {
		return nil, nil, fmt.Errorf("agree on a key: %w", err)
	}
	keys, err := hkdf.Key(sha256.New, shared, secret, channelInfo+string(hello)+string(reply), 2*KeySize)
	if err != nil {
		return nil, nil, fmt.Errorf("derive keys: %w", err)
	}
	if fromPhone, err = newAEAD(keys[:KeySize]); err != nil {
		return nil, nil, err
	}
	fromComputer, err = newAEAD(keys[KeySize:])
	return fromPhone, fromComputer, err
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// nonce never repeats, because each direction has its own key and counts its frames.
func nonce(counter uint64) []byte {
	return binary.BigEndian.AppendUint64(make([]byte, 4, 12), counter)
}

// Seal turns a message into one or more frames. The first byte of a frame says if there are more.
func (c *Channel) Seal(message []byte) [][]byte {
	var frames [][]byte
	for {
		size := min(len(message), maxChunk)
		plain := make([]byte, 1, size+1)
		if size < len(message) {
			plain[0] = 1
		}
		frames = append(frames, c.seal.Seal(nil, nonce(c.sealed), append(plain, message[:size]...), nil))
		c.sealed++
		if message = message[size:]; len(message) == 0 {
			return frames
		}
	}
}

// Open returns a whole message, or nil while there are frames missing.
func (c *Channel) Open(frame []byte) ([]byte, error) {
	plain, err := c.open.Open(nil, nonce(c.unsealed), frame, nil)
	if err != nil || len(plain) == 0 {
		return nil, errors.New("the frame of the phone is not valid")
	}
	c.unsealed++
	if len(c.partial)+len(plain) > maxPhoneMessage {
		return nil, errors.New("the message of the phone is too large")
	}
	message := append(c.partial, plain[1:]...)
	if plain[0] == 1 {
		c.partial = message
		return nil, nil
	}
	c.partial = nil
	return message, nil
}
