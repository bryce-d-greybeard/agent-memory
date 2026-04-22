// Package auth provides lightweight key generation and challenge signing helpers.
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// KeyPair holds one Ed25519 public/private keypair.
type KeyPair struct {
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

// GenerateKeyPair creates a new Ed25519 keypair.
func GenerateKeyPair() (KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return KeyPair{}, fmt.Errorf("generate ed25519 keypair: %w", err)
	}
	return KeyPair{Public: pub, Private: priv}, nil
}

// NewChallenge returns a fresh random challenge.
func NewChallenge() ([]byte, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("generate challenge: %w", err)
	}
	return buf, nil
}

// Sign signs a challenge digest with an Ed25519 private key.
func Sign(private ed25519.PrivateKey, challenge []byte) []byte {
	sum := sha256.Sum256(challenge)
	return ed25519.Sign(private, sum[:])
}

// Verify checks a challenge signature against an Ed25519 public key.
func Verify(public ed25519.PublicKey, challenge, sig []byte) bool {
	sum := sha256.Sum256(challenge)
	return ed25519.Verify(public, sum[:], sig)
}

// Encode base64-encodes raw bytes.
func Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Decode base64-decodes raw bytes.
func Decode(data string) ([]byte, error) {
	out, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}
	return out, nil
}
