package familygift

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

type Crypto struct {
	gcm cipher.AEAD
}

func NewCrypto(encodedKey string) (*Crypto, error) {
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return nil, errors.New("familygift: invalid encryption key encoding")
	}

	if len(key) != 32 {
		return nil, errors.New("familygift: encryption key must be 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &Crypto{gcm: gcm}, nil
}

func (c *Crypto) Encrypt(value string, associatedData string) ([]byte, error) {
	nonce := make([]byte, c.gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return c.gcm.Seal(
		nonce,
		nonce,
		[]byte(value),
		[]byte(associatedData),
	), nil
}

func (c *Crypto) Decrypt(data []byte, associatedData string) (string, error) {
	nonceSize := c.gcm.NonceSize()

	if len(data) < nonceSize+c.gcm.Overhead() {
		return "", errors.New("familygift: invalid encrypted data")
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	plaintext, err := c.gcm.Open(
		nil,
		nonce,
		ciphertext,
		[]byte(associatedData),
	)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
