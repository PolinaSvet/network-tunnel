// Структура пакета с имитацией протокола
// vpn/vpn-project/internal/obfuscation/packet.go

package obfuscation

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

// PacketType тип пакета
type PacketType uint8

const (
	TypeInitial    PacketType = 0x00
	TypeHandshake  PacketType = 0x01
	TypeProtected  PacketType = 0x02
	TypeRetry      PacketType = 0x03
	TypeVersionNeg PacketType = 0x04
)

// QuicLikePacket имитирует структуру QUIC пакета
type QuicLikePacket struct {
	Magic   uint32 // Магическое число (рандомное при запуске)
	Header  QuicHeader
	Payload []byte
	Padding []byte
}

// QuicHeader заголовок в стиле QUIC
type QuicHeader struct {
	Flags        uint8
	Version      uint32
	DCIDLen      uint8
	SCIDLen      uint8
	DCID         []byte
	SCID         []byte
	PacketNumber uint32
	Length       uint32
}

// NewQuicLikePacket создает новый пакет в стиле QUIC
func NewQuicLikePacket(packetType PacketType, payload []byte) (*QuicLikePacket, error) {
	// Генерируем случайные Connection IDs
	dcid, err := generateRandomBytes(8)
	if err != nil {
		return nil, err
	}
	scid, err := generateRandomBytes(8)
	if err != nil {
		return nil, err
	}

	packetNum, err := generateRandomUint32()
	if err != nil {
		return nil, err
	}

	// Формируем флаги
	var flags uint8 = 0x80
	flags |= uint8(packetType) << 4

	header := QuicHeader{
		Flags:        flags,
		Version:      0x709a50c4,
		DCIDLen:      8,
		SCIDLen:      8,
		DCID:         dcid,
		SCID:         scid,
		PacketNumber: packetNum,
		Length:       uint32(len(payload)),
	}

	return &QuicLikePacket{
		Magic:   GenerateMagic(), // ← ЗДЕСЬ ИСПОЛЬЗУЕТСЯ МАГИЧЕСКОЕ ЧИСЛО
		Header:  header,
		Payload: payload,
	}, nil
}

// Encode кодирует пакет в байты
func (p *QuicLikePacket) Encode() ([]byte, error) {
	// Сначала магическое число (4 байта)
	buf := make([]byte, 0, 4+1+4+1+1+8+8+4+4+len(p.Payload)+len(p.Padding))

	// Магическое число
	magicBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(magicBytes, p.Magic)
	buf = append(buf, magicBytes...)

	// Флаги
	buf = append(buf, p.Header.Flags)

	// Версия
	versionBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(versionBytes, p.Header.Version)
	buf = append(buf, versionBytes...)

	// DCID Len и DCID
	buf = append(buf, p.Header.DCIDLen)
	buf = append(buf, p.Header.DCID...)

	// SCID Len и SCID
	buf = append(buf, p.Header.SCIDLen)
	buf = append(buf, p.Header.SCID...)

	// Packet Number
	pnBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(pnBytes, p.Header.PacketNumber)
	buf = append(buf, pnBytes...)

	// Length
	lenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBytes, p.Header.Length)
	buf = append(buf, lenBytes...)

	// Payload
	buf = append(buf, p.Payload...)

	// Padding
	buf = append(buf, p.Padding...)

	return buf, nil
}

// DecodeQuicLikePacket декодирует пакет из байтов
func DecodeQuicLikePacket(data []byte) (*QuicLikePacket, error) {
	// Минимальный размер: 1(flags) + 4(version) + 1(dcid_len) + 8(dcid) + 1(scid_len) + 8(scid) + 4(packet_number) + 4(length) = 31
	if len(data) < 31 {
		return nil, fmt.Errorf("packet too short: %d bytes, need 31", len(data))
	}

	packet := &QuicLikePacket{}
	offset := 0

	// Флаги
	packet.Header.Flags = data[offset]
	offset++

	// Проверяем, что это длинный заголовок
	if (packet.Header.Flags & 0x80) == 0 {
		return nil, fmt.Errorf("not a long header packet")
	}

	// Версия
	packet.Header.Version = binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	// DCID Len
	packet.Header.DCIDLen = data[offset]
	offset++

	// DCID
	if offset+int(packet.Header.DCIDLen) > len(data) {
		return nil, fmt.Errorf("DCID exceeds packet")
	}
	if packet.Header.DCIDLen > 0 {
		packet.Header.DCID = data[offset : offset+int(packet.Header.DCIDLen)]
		offset += int(packet.Header.DCIDLen)
	}

	// SCID Len
	if offset >= len(data) {
		return nil, fmt.Errorf("SCID Len missing")
	}
	packet.Header.SCIDLen = data[offset]
	offset++

	// SCID
	if offset+int(packet.Header.SCIDLen) > len(data) {
		return nil, fmt.Errorf("SCID exceeds packet")
	}
	if packet.Header.SCIDLen > 0 {
		packet.Header.SCID = data[offset : offset+int(packet.Header.SCIDLen)]
		offset += int(packet.Header.SCIDLen)
	}

	// Packet Number
	if offset+4 > len(data) {
		return nil, fmt.Errorf("packet number missing")
	}
	packet.Header.PacketNumber = binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	// Length
	if offset+4 > len(data) {
		return nil, fmt.Errorf("length field missing")
	}
	packet.Header.Length = binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	// Проверяем, что длина не больше оставшихся данных
	if int(packet.Header.Length) > len(data)-offset {
		return nil, fmt.Errorf("payload length mismatch: need %d, have %d",
			packet.Header.Length, len(data)-offset)
	}

	// Payload
	if packet.Header.Length > 0 {
		packet.Payload = data[offset : offset+int(packet.Header.Length)]
		offset += int(packet.Header.Length)
	}

	// Padding (остаток)
	if offset < len(data) {
		packet.Padding = data[offset:]
	}

	return packet, nil
}

// generateRandomBytes генерирует случайные байты
func generateRandomBytes(n int) ([]byte, error) {
	buf := make([]byte, n)
	_, err := rand.Read(buf)
	return buf, err
}

// generateRandomUint32 генерирует случайное 32-битное число
func generateRandomUint32() (uint32, error) {
	buf := make([]byte, 4)
	_, err := rand.Read(buf)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(buf), nil
}
