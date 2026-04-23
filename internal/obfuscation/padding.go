// Случайный padding
// vpn/vpn-project/internal/obfuscation/padding.go

package obfuscation

import (
	"crypto/rand"
)

// PaddingConfig конфигурация padding
type PaddingConfig struct {
	Enabled     bool
	MinPadding  int
	MaxPadding  int
	Probability float64 // Вероятность добавления padding (0-1)
}

// DefaultPaddingConfig возвращает конфигурацию по умолчанию
func DefaultPaddingConfig() PaddingConfig {
	return PaddingConfig{
		Enabled:     true,
		MinPadding:  0,
		MaxPadding:  256,
		Probability: 0.7, // 70% пакетов с padding
	}
}

// randomByte возвращает случайный байт
func randomByte() (byte, error) {
	buf := make([]byte, 1)
	_, err := rand.Read(buf)
	if err != nil {
		return 0, err
	}
	return buf[0], nil
}

// randomInt возвращает случайное целое число от 0 до max-1
func randomInt(max int) (int, error) {
	if max <= 0 {
		return 0, nil
	}
	buf := make([]byte, 2)
	_, err := rand.Read(buf)
	if err != nil {
		return 0, err
	}
	return int(buf[0])<<8 | int(buf[1]), nil
}

// AddRandomPadding добавляет случайный padding к данным
func AddRandomPadding(data []byte, cfg PaddingConfig) ([]byte, error) {
	if !cfg.Enabled {
		return data, nil
	}

	// Случайно решаем, добавлять ли padding
	randByte := make([]byte, 1)
	if _, err := rand.Read(randByte); err != nil {
		return data, err
	}

	// Вероятность добавления padding (70%)
	if float64(randByte[0])/255.0 > cfg.Probability {
		return data, nil
	}

	// Вычисляем размер padding (0-256 байт)
	randSize := make([]byte, 2)
	if _, err := rand.Read(randSize); err != nil {
		return data, err
	}
	paddingSize := cfg.MinPadding + int(randSize[0])%(cfg.MaxPadding-cfg.MinPadding)

	// Генерируем случайные байты для padding
	padding := make([]byte, paddingSize)
	rand.Read(padding)

	return append(data, padding...), nil
}

/*
// AddRandomPadding добавляет случайный padding к данным
func AddRandomPadding(data []byte, cfg PaddingConfig) ([]byte, error) {
	if !cfg.Enabled {
		return data, nil
	}

	// Случайно решаем, добавлять ли padding
	randByte, err := randomByte()
	if err != nil {
		return data, err
	}

	// Вероятность добавления padding
	if float64(randByte)/255.0 > cfg.Probability {
		return data, nil
	}

	// Вычисляем размер padding
	paddingRange := cfg.MaxPadding - cfg.MinPadding
	paddingSize := cfg.MinPadding

	if paddingRange > 0 {
		randVal, err := randomInt(paddingRange)
		if err != nil {
			return data, err
		}
		paddingSize = cfg.MinPadding + randVal%paddingRange
	}

	// Генерируем случайные байты для padding
	padding := make([]byte, paddingSize)
	_, err = rand.Read(padding)
	if err != nil {
		return data, err
	}

	return append(data, padding...), nil
}*/

// RemovePadding удаляет padding (на стороне сервера)
func RemovePadding(data []byte, originalSize int) []byte {
	if len(data) <= originalSize {
		return data
	}
	return data[:originalSize]
}
