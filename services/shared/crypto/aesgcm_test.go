package crypto

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key, err := SecretKey(strings.Repeat("ab", 32)) // 64 hex chars -> 32 bytes
	if err != nil {
		t.Fatal(err)
	}
	secret := "sk-ant-secret-value"

	enc, err := Encrypt(key, secret)
	if err != nil {
		t.Fatal(err)
	}
	if enc == secret {
		t.Fatal("ciphertext should not equal plaintext")
	}
	if strings.Contains(enc, secret) {
		t.Fatal("ciphertext must not contain plaintext")
	}

	dec, err := Decrypt([]byte(key), enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != secret {
		t.Fatalf("round trip mismatch: got %q want %q", dec, secret)
	}
}

func TestEncryptProducesUniqueNonces(t *testing.T) {
	key, _ := SecretKey(strings.Repeat("cd", 32))
	a, _ := Encrypt(key, "same")
	b, _ := Encrypt(key, "same")
	if a == b {
		t.Fatal("two encryptions of the same plaintext must differ (random nonce)")
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	key1, _ := SecretKey(strings.Repeat("ab", 32))
	key2, _ := SecretKey(strings.Repeat("ef", 32))
	enc, err := Encrypt(key1, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decrypt(key2, enc); err == nil {
		t.Fatal("expected error decrypting with wrong key")
	}
}

func TestSecretKeyValidation(t *testing.T) {
	if _, err := SecretKey(""); err == nil {
		t.Fatal("expected error for empty key")
	}
	if _, err := SecretKey("zz"); err == nil {
		t.Fatal("expected error for non-hex key")
	}
	if _, err := SecretKey(strings.Repeat("ab", 16)); err == nil {
		t.Fatal("expected error for wrong-length key")
	}
	if _, err := SecretKey(strings.Repeat("ab", 32)); err != nil {
		t.Fatal("expected 32-byte key to be accepted")
	}
}
