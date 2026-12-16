package familygift

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestCrypto(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))

	c, err := NewCrypto(key)
	if err != nil {
		t.Fatal(err)
	}

	original := "test-familygift-token"
	aad := "user:1:access_token"

	encrypted, err := c.Encrypt(original, aad)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(encrypted, []byte(original)) {
		t.Fatal("Token stored in plaintext")
	}

	decrypted, err := c.Decrypt(encrypted, aad)
	if err != nil {
		t.Fatal(err)
	}

	if decrypted != original {
		t.Fatal("Decrypted token does not match")
	}

	encrypted2, err := c.Encrypt(original, aad)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(encrypted, encrypted2) {
		t.Fatal("Encryption must use a random nonce")
	}
}

func TestCryptoInvalidKey(t *testing.T) {
	_, err := NewCrypto("invalid-key")

	if err == nil {
		t.Fatal("Expected invalid key error")
	}
}

func TestCryptoWrongUser(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	c, err := NewCrypto(key)
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := c.Encrypt("test-token", "user:1:access_token")
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Decrypt(encrypted, "user:2:access_token")
	if err == nil {
		t.Fatal("Decryption should fail for another user")
	}
}

func TestCryptoTamperedData(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	c, err := NewCrypto(key)
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := c.Encrypt("test-token", "user:1:access_token")
	if err != nil {
		t.Fatal(err)
	}

	encrypted[len(encrypted)-1] ^= 0xFF

	_, err = c.Decrypt(encrypted, "user:1:access_token")
	if err == nil {
		t.Fatal("Tampered data should be rejected")
	}
}
