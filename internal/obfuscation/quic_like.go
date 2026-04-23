package obfuscation

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

// QuicShortHeader имитация короткого заголовка QUIC (для 1-RTT)
type QuicShortHeader struct {
	HeaderForm   bool   // false для короткого заголовка
	FixedBit     bool   // всегда 1
	SpinBit      bool   // бит спина
	Reserved     uint8  // зарезервировано
	KeyPhase     bool   // фаза ключа
	PacketNumber uint32 // номер пакета
	DCID         []byte // Destination Connection ID (8 байт)
}

// NewQuicShortHeader создает короткий заголовок QUIC
func NewQuicShortHeader(dcid []byte) *QuicShortHeader {

	randNum, _ := generateRandomUint32()

	return &QuicShortHeader{
		HeaderForm:   false,
		FixedBit:     true,
		SpinBit:      false,
		Reserved:     0,
		KeyPhase:     false,
		PacketNumber: randNum,
		DCID:         dcid,
	}
}

// Encode кодирует короткий заголовок в байты
func (h *QuicShortHeader) Encode() ([]byte, error) {
	if len(h.DCID) != 8 {
		return nil, fmt.Errorf("DCID must be 8 bytes, got %d", len(h.DCID))
	}

	buf := make([]byte, 1+8+4)

	// Первый байт: HeaderForm(0) | FixedBit(1) | SpinBit(1) | Reserved(2) | KeyPhase(1) | PacketNumberLen(2)
	firstByte := byte(0)
	if h.FixedBit {
		firstByte |= 0x40
	}
	if h.SpinBit {
		firstByte |= 0x20
	}
	if h.KeyPhase {
		firstByte |= 0x04
	}
	firstByte |= (h.Reserved & 0x03) << 2
	// PacketNumberLen = 3 (4 байта)
	firstByte |= 0x03
	buf[0] = firstByte

	// DCID (8 байт)
	copy(buf[1:9], h.DCID)

	// Packet Number (4 байта)
	binary.BigEndian.PutUint32(buf[9:13], h.PacketNumber)

	return buf, nil
}

// DecodeQuicShortHeader декодирует короткий заголовок QUIC
func DecodeQuicShortHeader(data []byte) (*QuicShortHeader, error) {
	if len(data) < 13 {
		return nil, fmt.Errorf("packet too short: need 13 bytes, got %d", len(data))
	}

	header := &QuicShortHeader{}
	firstByte := data[0]

	// Проверяем, что это короткий заголовок (HeaderForm = 0)
	if (firstByte & 0x80) != 0 {
		return nil, fmt.Errorf("not a short header packet (HeaderForm=1)")
	}

	header.HeaderForm = false
	header.FixedBit = (firstByte & 0x40) != 0
	header.SpinBit = (firstByte & 0x20) != 0
	header.KeyPhase = (firstByte & 0x04) != 0
	header.Reserved = (firstByte >> 2) & 0x03

	// DCID (8 байт)
	header.DCID = make([]byte, 8)
	copy(header.DCID, data[1:9])

	// Packet Number
	header.PacketNumber = binary.BigEndian.Uint32(data[9:13])

	return header, nil
}

// NewQuicProtectedPacket создает защищенный пакет (1-RTT)
func NewQuicProtectedPacket(dcid []byte, encryptedData []byte) ([]byte, error) {
	if len(dcid) != 8 {
		return nil, fmt.Errorf("DCID must be 8 bytes, got %d", len(dcid))
	}

	header := NewQuicShortHeader(dcid)
	headerBytes, err := header.Encode()
	if err != nil {
		return nil, err
	}

	packet := make([]byte, len(headerBytes)+len(encryptedData))
	copy(packet[:len(headerBytes)], headerBytes)
	copy(packet[len(headerBytes):], encryptedData)

	return packet, nil
}

// DecodeQuicProtectedPacket декодирует защищенный QUIC-пакет
func DecodeQuicProtectedPacket(data []byte) ([]byte, error) {
	if len(data) < 13 {
		return nil, fmt.Errorf("packet too short for QUIC: %d bytes", len(data))
	}

	// Проверяем, что это короткий заголовок
	if (data[0] & 0x80) != 0 {
		return nil, fmt.Errorf("not a short header packet")
	}

	// Пропускаем заголовок: 1 байт флагов + 8 байт DCID + 4 байта packet number = 13 байт
	headerLen := 13
	if len(data) <= headerLen {
		return nil, fmt.Errorf("no payload after header")
	}

	return data[headerLen:], nil
}

// GenerateQuicConnectionID генерирует случайный Connection ID (8 байт)
func GenerateQuicConnectionID() ([]byte, error) {
	id := make([]byte, 8)
	_, err := rand.Read(id)
	return id, err
}
