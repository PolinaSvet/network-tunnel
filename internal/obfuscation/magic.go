package obfuscation

import (
	"crypto/rand"
	"encoding/binary"
	"sync"
)

var (
	magicNumber uint32
	magicOnce   sync.Once
)

// GenerateMagic генерирует случайное магическое число при первом вызове
func GenerateMagic() uint32 {
	magicOnce.Do(func() {
		buf := make([]byte, 4)
		_, err := rand.Read(buf)
		if err != nil {
			// fallback, но такого не должно быть
			magicNumber = 0xDEADBEEF
			return
		}
		magicNumber = binary.BigEndian.Uint32(buf)
	})
	return magicNumber
}

// GetMagicBytes возвращает магическое число в виде байтов
func GetMagicBytes() []byte {
	magic := GenerateMagic()
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, magic)
	return buf
}
