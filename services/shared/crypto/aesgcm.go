// Package crypto provides authenticated encryption helpers for sensitive
// values stored at rest (e.g. AI API keys). It uses AES-256-GCM with a
// random 12-byte nonce per encryption. The key is supplied by the operator
// via DEVLENS_SECRET_KEY (hex, 32 bytes) and is never logged.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

var errInvalidKey = errors.New("invalid secret key: must be 32 bytes hex")

// SecretKey parses a hex-encoded 32-byte key.
func SecretKey(hexKey string) ([]byte, error) {
	if hexKey == "" {
		return nil, fmt.Errorf("%w (set DEVLENS_SECRET_KEY)", errInvalidKey)
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalidKey, err)
	}
	if len(key) != 32 {
		return nil, errInvalidKey
	}
	return key, nil
}

// RandomKey generates a fresh random 32-byte key (hex-encoded).
// It is used when the operator does not supply DEVLENS_SECRET_KEY, so a
// deployment can boot with zero configuration.
func RandomKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// Encrypt seals plaintext with AES-256-GCM and returns hex( nonce + ciphertext ).
func Encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(append(nonce, ct...)), nil
}

// Decrypt unseals output from Encrypt.
func Decrypt(key []byte, encoded string) (string, error) {
	raw, err := hex.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, ct := raw[:nonceSize], raw[nonceSize:]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
