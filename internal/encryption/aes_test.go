package encryption

import (
	"bytes"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	passphrase := "super-secret-key"
	originalText := []byte("Hello, this is a secret browser profile data!")

	// 1. Test successful encryption/decryption
	ciphertext, err := Encrypt(originalText, passphrase)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if bytes.Equal(ciphertext, originalText) {
		t.Fatal("Ciphertext should not match plaintext")
	}

	decrypted, err := Decrypt(ciphertext, passphrase)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if !bytes.Equal(decrypted, originalText) {
		t.Fatalf("Decrypted text mismatch. Expected %s, got %s", originalText, decrypted)
	}

	// 2. Test decryption with wrong passphrase
	_, err = Decrypt(ciphertext, "wrong-passphrase")
	if err == nil {
		t.Fatal("Decryption should have failed with wrong passphrase")
	}

	// 3. Test tampering with ciphertext
	ciphertext[len(ciphertext)-1] ^= 0xFF
	_, err = Decrypt(ciphertext, passphrase)
	if err == nil {
		t.Fatal("Decryption should have failed with tampered ciphertext")
	}
}

func TestDeriveKeyConsistency(t *testing.T) {
	passphrase := "test-pass"
	salt := []byte("1234567890123456")

	key1 := DeriveKey(passphrase, salt)
	key2 := DeriveKey(passphrase, salt)

	if !bytes.Equal(key1, key2) {
		t.Fatal("Derived keys should be consistent for same passphrase and salt")
	}
}
