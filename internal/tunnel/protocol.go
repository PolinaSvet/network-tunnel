package tunnel

import (
	"encoding/binary"
	"fmt"
)

// PacketType тип пакета
type PacketType uint8

const (
	// TypeData данные (IP пакет)
	TypeData PacketType = 0x01
	// TypeKeepAlive keepalive пакет
	TypeKeepAlive PacketType = 0x02
	// TypeHandshake рукопожатие
	TypeHandshake PacketType = 0x03
)

// Packet структура пакета
type Packet struct {
	Version uint8      // Версия протокола (1)
	Type    PacketType // Тип пакета
	Length  uint16     // Длина данных
	Data    []byte     // Данные (может быть зашифрованы)
}

// EncryptedPacket зашифрованный пакет
type EncryptedPacket struct {
	Nonce      [12]byte // Nonce для шифрования
	Ciphertext []byte   // Зашифрованные данные
}

// HeaderSize размер заголовка
const HeaderSize = 4 // Version(1) + Type(1) + Length(2)

// Encode кодирует пакет в байты
func (p *Packet) Encode() ([]byte, error) {
	if p.Version != 1 {
		return nil, fmt.Errorf("неподдерживаемая версия протокола: %d", p.Version)
	}

	if len(p.Data) > 65535 {
		return nil, fmt.Errorf("данные слишком большие: %d", len(p.Data))
	}

	buf := make([]byte, HeaderSize+len(p.Data))

	buf[0] = p.Version
	buf[1] = byte(p.Type)
	binary.BigEndian.PutUint16(buf[2:4], uint16(len(p.Data)))
	copy(buf[4:], p.Data)

	return buf, nil
}

// Decode декодирует пакет из байтов
func Decode(data []byte) (*Packet, error) {
	if len(data) < HeaderSize {
		return nil, fmt.Errorf("пакет слишком маленький: %d байт", len(data))
	}

	version := data[0]
	if version != 1 {
		return nil, fmt.Errorf("неподдерживаемая версия протокола: %d", version)
	}

	packet := &Packet{
		Version: version,
		Type:    PacketType(data[1]),
		Length:  binary.BigEndian.Uint16(data[2:4]),
	}

	if int(packet.Length) != len(data)-HeaderSize {
		return nil, fmt.Errorf("несоответствие длины: ожидалось %d, получено %d",
			packet.Length, len(data)-HeaderSize)
	}

	if packet.Length > 0 {
		packet.Data = make([]byte, packet.Length)
		copy(packet.Data, data[4:])
	}

	return packet, nil
}

// NewDataPacket создает пакет с данными
func NewDataPacket(data []byte) *Packet {
	return &Packet{
		Version: 1,
		Type:    TypeData,
		Length:  uint16(len(data)),
		Data:    data,
	}
}

// NewHandshakePacket создает пакет рукопожатия
func NewHandshakePacket(data []byte) *Packet {
	return &Packet{
		Version: 1,
		Type:    TypeHandshake,
		Length:  uint16(len(data)),
		Data:    data,
	}
}

// NewKeepAlivePacket создает keepalive пакет
func NewKeepAlivePacket() *Packet {
	return &Packet{
		Version: 1,
		Type:    TypeKeepAlive,
		Length:  0,
		Data:    nil,
	}
}

// ObfuscatedPacket расширенная структура с обфускацией
type ObfuscatedPacket struct {
	Magic   uint32
	Version uint8
	Type    PacketType
	Length  uint32
	Data    []byte
}

// EncodeObfuscated кодирует пакет с обфускацией
func (p *ObfuscatedPacket) EncodeObfuscated() ([]byte, error) {
	buf := make([]byte, 4+1+1+4+len(p.Data))

	// Magic (4 байта)
	binary.BigEndian.PutUint32(buf[0:4], p.Magic)
	// Version (1 байт)
	buf[4] = p.Version
	// Type (1 байт)
	buf[5] = byte(p.Type)
	// Length (4 байта)
	binary.BigEndian.PutUint32(buf[6:10], p.Length)
	// Data
	copy(buf[10:], p.Data)

	return buf, nil
}

// DecodeObfuscated декодирует пакет с обфускацией
func DecodeObfuscated(data []byte) (*ObfuscatedPacket, error) {
	if len(data) < 10 {
		return nil, fmt.Errorf("packet too short: %d", len(data))
	}

	return &ObfuscatedPacket{
		Magic:   binary.BigEndian.Uint32(data[0:4]),
		Version: data[4],
		Type:    PacketType(data[5]),
		Length:  binary.BigEndian.Uint32(data[6:10]),
		Data:    data[10:],
	}, nil
}
