package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
)

// CipherType тип шифра
type CipherType string

const (
	AES256GCM        CipherType = "aes-256-gcm"
	ChaCha20Poly1305 CipherType = "chacha20-poly1305"
)

// Cipher интерфейс для шифрования
type Cipher interface {
	// Encrypt шифрует данные
	Encrypt(plaintext []byte) ([]byte, error)
	// Decrypt расшифровывает данные
	Decrypt(ciphertext []byte) ([]byte, error)
	// Overhead возвращает размер накладных расходов (nonce + tag)
	Overhead() int
}

// AESGCMImpl реализация AES-256-GCM
type AESGCMImpl struct {
	key      []byte
	aead     cipher.AEAD
	nonceLen int
}

// NewAESGCM создает новый AES-256-GCM шифр
func NewAESGCM(key []byte) (*AESGCMImpl, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("AES-256 требует 32 байта ключа, получено %d", len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания AES блока: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания GCM: %w", err)
	}

	return &AESGCMImpl{
		key:      key,
		aead:     aead,
		nonceLen: 12, // GCM рекомендует 12 байт nonce
	}, nil
}

// Encrypt шифрует данные
func (c *AESGCMImpl) Encrypt(plaintext []byte) ([]byte, error) {
	// Генерируем случайный nonce
	nonce := make([]byte, c.nonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("ошибка генерации nonce: %w", err)
	}

	// Шифруем: nonce + ciphertext + tag
	ciphertext := c.aead.Seal(nil, nonce, plaintext, nil)

	// Объединяем nonce и ciphertext
	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

// Decrypt расшифровывает данные
func (c *AESGCMImpl) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < c.nonceLen {
		return nil, fmt.Errorf("данные слишком короткие: %d < %d", len(ciphertext), c.nonceLen)
	}

	// Извлекаем nonce и зашифрованные данные
	nonce := ciphertext[:c.nonceLen]
	encrypted := ciphertext[c.nonceLen:]

	// Расшифровываем
	plaintext, err := c.aead.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка расшифровки: %w", err)
	}

	return plaintext, nil
}

// Overhead возвращает размер накладных расходов
func (c *AESGCMImpl) Overhead() int {
	return c.nonceLen + c.aead.Overhead()
}

// ChaCha20Poly1305Impl реализация ChaCha20-Poly1305
type ChaCha20Poly1305Impl struct {
	key      []byte
	aead     cipher.AEAD
	nonceLen int
}

// NewChaCha20Poly1305 создает новый ChaCha20-Poly1305 шифр
func NewChaCha20Poly1305(key []byte) (*ChaCha20Poly1305Impl, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("ChaCha20-Poly1305 требует 32 байта ключа, получено %d", len(key))
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания ChaCha20-Poly1305: %w", err)
	}

	return &ChaCha20Poly1305Impl{
		key:      key,
		aead:     aead,
		nonceLen: chacha20poly1305.NonceSize,
	}, nil
}

// Encrypt шифрует данные
func (c *ChaCha20Poly1305Impl) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, c.nonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("ошибка генерации nonce: %w", err)
	}

	ciphertext := c.aead.Seal(nil, nonce, plaintext, nil)

	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

// Decrypt расшифровывает данные
func (c *ChaCha20Poly1305Impl) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < c.nonceLen {
		return nil, fmt.Errorf("данные слишком короткие: %d < %d", len(ciphertext), c.nonceLen)
	}

	nonce := ciphertext[:c.nonceLen]
	encrypted := ciphertext[c.nonceLen:]

	plaintext, err := c.aead.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка расшифровки: %w", err)
	}

	return plaintext, nil
}

// Overhead возвращает размер накладных расходов
func (c *ChaCha20Poly1305Impl) Overhead() int {
	return c.nonceLen + c.aead.Overhead()
}

// NewCipher создает шифр указанного типа
func NewCipher(cipherType CipherType, key []byte) (Cipher, error) {
	switch cipherType {
	case AES256GCM:
		return NewAESGCM(key)
	case ChaCha20Poly1305:
		return NewChaCha20Poly1305(key)
	default:
		return nil, fmt.Errorf("неподдерживаемый тип шифра: %s", cipherType)
	}
}
