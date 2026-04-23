// vpn/vpn-project/internal/obfuscation/simple.go
package obfuscation

import (
	"encoding/binary"
	"fmt"
)

// SimplePacket простой обфусцированный пакет
type SimplePacket struct {
	Magic   uint32
	Length  uint16
	Payload []byte
	Padding []byte
}

// NewSimplePacket создает простой обфусцированный пакет
func NewSimplePacket(payload []byte) *SimplePacket {
	return &SimplePacket{
		Magic:   GenerateMagic(),
		Length:  uint16(len(payload)),
		Payload: payload,
	}
}

// Encode кодирует пакет
func (p *SimplePacket) Encode() ([]byte, error) {
	buf := make([]byte, 4+2+len(p.Payload)+len(p.Padding))

	binary.BigEndian.PutUint32(buf[0:4], p.Magic)
	binary.BigEndian.PutUint16(buf[4:6], p.Length)
	copy(buf[6:6+len(p.Payload)], p.Payload)
	if len(p.Padding) > 0 {
		copy(buf[6+len(p.Payload):], p.Padding)
	}

	return buf, nil
}

// DecodeSimplePacket декодирует пакет
func DecodeSimplePacket(data []byte) (*SimplePacket, error) {
	if len(data) < 6 {
		return nil, fmt.Errorf("packet too short: %d", len(data))
	}

	magic := binary.BigEndian.Uint32(data[0:4])
	length := binary.BigEndian.Uint16(data[4:6])

	if int(length) > len(data)-6 {
		return nil, fmt.Errorf("length mismatch: need %d, have %d", length, len(data)-6)
	}

	return &SimplePacket{
		Magic:   magic,
		Length:  length,
		Payload: data[6 : 6+length],
		Padding: data[6+length:],
	}, nil
}
