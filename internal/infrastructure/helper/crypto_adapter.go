package helper

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"strings"

	"BE-FINANCE/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type cryptoAdapter struct {
	aesKey []byte
}

func NewCryptoAdapter(aesKey string) domain.CryptoService {
	return &cryptoAdapter{
		aesKey: []byte(strings.TrimSpace(aesKey)),
	}
}

func (c *cryptoAdapter) decryptFromFE(enc string) (string, error) {
	// AES key tidak dikonfigurasi → mode plaintext (tanpa enkripsi dari FE)
	if len(c.aesKey) == 0 {
		return enc, nil
	}

	// AES key ada tapi panjangnya salah → misconfiguration
	if len(c.aesKey) != 32 {
		return "", fmt.Errorf("invalid AES key: key must be exactly 32 bytes, got %d", len(c.aesKey))
	}

	data, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(enc)
		if err != nil {
			data, err = base64.URLEncoding.DecodeString(enc)
			if err != nil {
				data, err = base64.RawURLEncoding.DecodeString(enc)
				if err != nil {
					return "", fmt.Errorf("failed to decode base64 input: %w", err)
				}
			}
		}
	}

	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return "", fmt.Errorf("invalid aes key: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("could not init gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) <= nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	pt, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(pt), nil
}

func (c *cryptoAdapter) HashPasswordFromFE(enc string) (string, error) {
	plainPassword, err := c.decryptFromFE(enc)
	if err != nil {
		return "", err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func (c *cryptoAdapter) ComparePassword(hashedPassword string, encryptedPasswordFromFE string) error {
	plainPassword, err := c.decryptFromFE(encryptedPasswordFromFE)
	if err != nil {
		return err
	}

	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
}
