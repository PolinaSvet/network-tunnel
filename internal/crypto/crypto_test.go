package crypto

import (
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAESGCM(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)

	cipher, err := NewAESGCM(key)
	require.NoError(t, err)

	plaintext := []byte("Hello, VPN! This is a test message.")

	ciphertext, err := cipher.Encrypt(plaintext)
	require.NoError(t, err)

	decrypted, err := cipher.Decrypt(ciphertext)
	require.NoError(t, err)

	assert.Equal(t, plaintext, decrypted)
}

func TestChaCha20Poly1305(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)

	cipher, err := NewChaCha20Poly1305(key)
	require.NoError(t, err)

	plaintext := []byte("Hello, VPN! This is a test message.")

	ciphertext, err := cipher.Encrypt(plaintext)
	require.NoError(t, err)

	decrypted, err := cipher.Decrypt(ciphertext)
	require.NoError(t, err)

	assert.Equal(t, plaintext, decrypted)
}

func TestCipherOverhead(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)

	aes, _ := NewAESGCM(key)
	chacha, _ := NewChaCha20Poly1305(key)

	plaintext := []byte("test")

	aesEnc, _ := aes.Encrypt(plaintext)
	chachaEnc, _ := chacha.Encrypt(plaintext)

	assert.Equal(t, aes.Overhead(), len(aesEnc)-len(plaintext))
	assert.Equal(t, chacha.Overhead(), len(chachaEnc)-len(plaintext))
}

func TestNewCipher(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)

	// Тест AES
	cipher, err := NewCipher(AES256GCM, key)
	require.NoError(t, err)
	assert.NotNil(t, cipher)

	// Тест ChaCha20
	cipher, err = NewCipher(ChaCha20Poly1305, key)
	require.NoError(t, err)
	assert.NotNil(t, cipher)

	// Тест неподдерживаемого типа
	_, err = NewCipher("invalid", key)
	assert.Error(t, err)
}

func BenchmarkAESGCM_Encrypt(b *testing.B) {
	key := make([]byte, 32)
	rand.Read(key)
	cipher, _ := NewAESGCM(key)
	data := make([]byte, 1500)
	rand.Read(data)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cipher.Encrypt(data)
	}
}

func BenchmarkAESGCM_Decrypt(b *testing.B) {
	key := make([]byte, 32)
	rand.Read(key)
	cipher, _ := NewAESGCM(key)
	data := make([]byte, 1500)
	rand.Read(data)
	encrypted, _ := cipher.Encrypt(data)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cipher.Decrypt(encrypted)
	}
}

func BenchmarkChaCha20_Encrypt(b *testing.B) {
	key := make([]byte, 32)
	rand.Read(key)
	cipher, _ := NewChaCha20Poly1305(key)
	data := make([]byte, 1500)
	rand.Read(data)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cipher.Encrypt(data)
	}
}

func BenchmarkChaCha20_Decrypt(b *testing.B) {
	key := make([]byte, 32)
	rand.Read(key)
	cipher, _ := NewChaCha20Poly1305(key)
	data := make([]byte, 1500)
	rand.Read(data)
	encrypted, _ := cipher.Encrypt(data)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cipher.Decrypt(encrypted)
	}
}
