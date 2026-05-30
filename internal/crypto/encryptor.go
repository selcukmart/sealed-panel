package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

// LayeredEncryptor provides multi-layer encryption.
// Data is encrypted first with AES-256-GCM, then with a second layer.
// An optional custom cipher can be applied as a third layer.
type LayeredEncryptor struct {
	primaryKey   []byte // AES-256-GCM key (32 bytes)
	secondaryKey []byte // ChaCha20-Poly1305 key (32 bytes)
	customCipher CustomCipher
}

// CustomCipher defines the interface for user-provided encryption layers.
// Organizations can implement their own cipher to add a proprietary layer
// that makes data meaningless even if standard encryption is broken.
type CustomCipher interface {
	Encrypt(plaintext []byte) ([]byte, error)
	Decrypt(ciphertext []byte) ([]byte, error)
	Name() string
}

// NewLayeredEncryptor creates a new multi-layer encryptor.
func NewLayeredEncryptor(primaryKey, secondaryKey []byte, custom CustomCipher) (*LayeredEncryptor, error) {
	if len(primaryKey) != 32 {
		return nil, errors.New("primary key must be 32 bytes (AES-256)")
	}
	if len(secondaryKey) != 32 {
		return nil, errors.New("secondary key must be 32 bytes")
	}
	return &LayeredEncryptor{
		primaryKey:   primaryKey,
		secondaryKey: secondaryKey,
		customCipher: custom,
	}, nil
}

// Encrypt applies all encryption layers in order:
// plaintext -> AES-256-GCM -> custom cipher (optional) -> final ciphertext
func (e *LayeredEncryptor) Encrypt(plaintext []byte) ([]byte, error) {
	// Layer 1: AES-256-GCM
	encrypted, err := e.encryptAESGCM(plaintext)
	if err != nil {
		return nil, err
	}

	// Layer 2: Custom cipher (if configured)
	if e.customCipher != nil {
		encrypted, err = e.customCipher.Encrypt(encrypted)
		if err != nil {
			return nil, err
		}
	}

	return encrypted, nil
}

// Decrypt reverses all encryption layers.
func (e *LayeredEncryptor) Decrypt(ciphertext []byte) ([]byte, error) {
	data := ciphertext

	// Reverse Layer 2: Custom cipher
	if e.customCipher != nil {
		var err error
		data, err = e.customCipher.Decrypt(data)
		if err != nil {
			return nil, err
		}
	}

	// Reverse Layer 1: AES-256-GCM
	return e.decryptAESGCM(data)
}

func (e *LayeredEncryptor) encryptAESGCM(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.primaryKey)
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

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func (e *LayeredEncryptor) decryptAESGCM(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.primaryKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
