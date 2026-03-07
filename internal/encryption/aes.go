package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	saltSize          = 16
	keySize           = 32
	DefaultIterations = 600000
	LegacyIterations  = 100000
)

// DeriveKey turns a passphrase and salt into a 32-byte key using the specified iterations.
func DeriveKey(passphrase string, salt []byte, iterations int) []byte {
	if iterations <= 0 {
		iterations = DefaultIterations
	}
	return pbkdf2.Key([]byte(passphrase), salt, iterations, keySize, sha256.New)
}

// Encrypt encrypts data using AES-GCM with a key derived from the passphrase with specific iterations.
func Encrypt(data []byte, passphrase string, iterations int) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := DeriveKey(passphrase, salt, iterations)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Output format: [salt][nonce][ciphertext]
	ciphertext := gcm.Seal(nil, nonce, data, nil)
	result := append(salt, nonce...)
	result = append(result, ciphertext...)

	return result, nil
}

// Decrypt decrypts data encrypted with Encrypt using the specified iterations.
func Decrypt(data []byte, passphrase string, iterations int) ([]byte, error) {
	if len(data) < saltSize+12 { // salt + minimum nonce
		return nil, fmt.Errorf("ciphertext too short")
	}

	if iterations <= 0 {
		iterations = LegacyIterations // Default for decryption if unknown is legacy (100k)
	}

	salt := data[:saltSize]
	key := DeriveKey(passphrase, salt, iterations)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	nonce := data[saltSize : saltSize+nonceSize]
	ciphertext := data[saltSize+nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed (wrong key or iteration count?): %w", err)
	}

	return plaintext, nil
}
