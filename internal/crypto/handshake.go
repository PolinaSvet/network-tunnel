package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/nacl/box"
)

// HandshakeResult результат рукопожатия
type HandshakeResult struct {
	SharedKey  []byte
	ClientKey  [32]byte
	ServerKey  [32]byte
	SessionKey []byte
}

// HandshakeServer выполняет рукопожатие на стороне сервера
func HandshakeServer(conn io.ReadWriter, serverKey *[32]byte) (*HandshakeResult, error) {
	// Генерируем эфемерную ключевую пару
	ephemeralPublic, ephemeralPrivate, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("ошибка генерации эфемерного ключа: %w", err)
	}

	// Отправляем публичный ключ клиенту
	if _, err := conn.Write(ephemeralPublic[:]); err != nil {
		return nil, fmt.Errorf("ошибка отправки публичного ключа: %w", err)
	}

	// Получаем публичный ключ клиента
	var clientPublic [32]byte
	if _, err := io.ReadFull(conn, clientPublic[:]); err != nil {
		return nil, fmt.Errorf("ошибка получения ключа клиента: %w", err)
	}

	// Вычисляем общий секрет
	var sharedSecret [32]byte
	box.Precompute(&sharedSecret, &clientPublic, ephemeralPrivate)

	// Вычисляем сессионный ключ (используем SHA256)
	sessionKey := sha256.Sum256(sharedSecret[:])

	return &HandshakeResult{
		SharedKey:  sharedSecret[:],
		ClientKey:  clientPublic,
		ServerKey:  *ephemeralPublic,
		SessionKey: sessionKey[:],
	}, nil
}

// HandshakeClient выполняет рукопожатие на стороне клиента
func HandshakeClient(conn io.ReadWriter) (*HandshakeResult, error) {
	// Генерируем эфемерную ключевую пару
	ephemeralPublic, ephemeralPrivate, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("ошибка генерации эфемерного ключа: %w", err)
	}

	// Получаем публичный ключ сервера
	var serverPublic [32]byte
	if _, err := io.ReadFull(conn, serverPublic[:]); err != nil {
		return nil, fmt.Errorf("ошибка получения ключа сервера: %w", err)
	}

	// Отправляем свой публичный ключ серверу
	if _, err := conn.Write(ephemeralPublic[:]); err != nil {
		return nil, fmt.Errorf("ошибка отправки публичного ключа: %w", err)
	}

	// Вычисляем общий секрет
	var sharedSecret [32]byte
	box.Precompute(&sharedSecret, &serverPublic, ephemeralPrivate)

	// Вычисляем сессионный ключ
	sessionKey := sha256.Sum256(sharedSecret[:])

	return &HandshakeResult{
		SharedKey:  sharedSecret[:],
		ClientKey:  *ephemeralPublic,
		ServerKey:  serverPublic,
		SessionKey: sessionKey[:],
	}, nil
}
