package security

import (
	"encoding/base64"
	"errors"
	"testing"
)

func TestAIKeyCipherRoundTrip(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	cipher := NewAIKeyCipher(key)
	if !cipher.Available() {
		t.Fatal("expected configured cipher")
	}
	encrypted, err := cipher.Encrypt("sk-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if string(encrypted) == "sk-secret-value" {
		t.Fatal("ciphertext must not contain plaintext")
	}
	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil || decrypted != "sk-secret-value" {
		t.Fatalf("round trip failed: %q, %v", decrypted, err)
	}

	other := NewAIKeyCipher(base64.StdEncoding.EncodeToString([]byte("abcdef0123456789abcdef0123456789")))
	if _, err = other.Decrypt(encrypted); err == nil {
		t.Fatal("wrong key should fail authentication")
	}
}

func TestAIKeyCipherUnavailable(t *testing.T) {
	for _, value := range []string{"", "not-base64", base64.StdEncoding.EncodeToString([]byte("short"))} {
		cipher := NewAIKeyCipher(value)
		if cipher.Available() {
			t.Fatalf("expected unavailable cipher for %q", value)
		}
		if _, err := cipher.Encrypt("secret"); !errors.Is(err, ErrAIEncryptionUnavailable) {
			t.Fatalf("expected unavailable error, got %v", err)
		}
	}
}
