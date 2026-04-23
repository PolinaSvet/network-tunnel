package obfuscation

import (
	"bytes"
	"testing"
)

func TestQuicShortHeader(t *testing.T) {
	// Создаем DCID (8 байт)
	dcid := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}

	// Создаем заголовок
	header := NewQuicShortHeader(dcid)
	header.FixedBit = true
	header.PacketNumber = 0x12345678

	// Кодируем
	encoded, err := header.Encode()
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Проверяем длину
	if len(encoded) != 13 {
		t.Fatalf("Expected 13 bytes, got %d", len(encoded))
	}

	// Проверяем первый байт (должен быть 0x40 + packet number len 3 = 0x43)
	expectedFirstByte := byte(0x40 | 0x03)
	if encoded[0] != expectedFirstByte {
		t.Fatalf("First byte: expected 0x%02x, got 0x%02x", expectedFirstByte, encoded[0])
	}

	// Проверяем DCID
	for i := 0; i < 8; i++ {
		if encoded[1+i] != dcid[i] {
			t.Fatalf("DCID byte %d: expected 0x%02x, got 0x%02x", i, dcid[i], encoded[1+i])
		}
	}

	// Декодируем
	decoded, err := DecodeQuicShortHeader(encoded)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Проверяем DCID после декодирования
	for i := 0; i < 8; i++ {
		if decoded.DCID[i] != dcid[i] {
			t.Fatalf("Decoded DCID byte %d: expected 0x%02x, got 0x%02x", i, dcid[i], decoded.DCID[i])
		}
	}

	// Проверяем PacketNumber
	if decoded.PacketNumber != 0x12345678 {
		t.Fatalf("PacketNumber: expected 0x12345678, got 0x%08x", decoded.PacketNumber)
	}

	t.Log("✅ QuicShortHeader test passed")
}

func TestNewQuicProtectedPacket(t *testing.T) {
	// Создаем DCID
	dcid := []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}

	// Тестовые данные
	payload := []byte("Hello QUIC! This is test payload for VPN obfuscation")

	// Создаем защищенный пакет
	packet, err := NewQuicProtectedPacket(dcid, payload)
	if err != nil {
		t.Fatalf("NewQuicProtectedPacket failed: %v", err)
	}

	// Проверяем минимальную длину
	if len(packet) < 13+len(payload) {
		t.Fatalf("Packet too short: %d bytes (expected at least %d)", len(packet), 13+len(payload))
	}

	// Декодируем payload
	decodedPayload, err := DecodeQuicProtectedPacket(packet)
	if err != nil {
		t.Fatalf("DecodeQuicProtectedPacket failed: %v", err)
	}

	// Проверяем, что payload совпадает
	if !bytes.Equal(decodedPayload, payload) {
		t.Fatalf("Payload mismatch:\n  Original: %x\n  Decoded:  %x", payload, decodedPayload)
	}

	t.Logf("✅ NewQuicProtectedPacket test passed: %d -> %d bytes", len(payload), len(packet))
}

func TestQuicRoundTrip(t *testing.T) {
	// Тестируем полный цикл: создание пакета -> кодирование -> декодирование -> получение payload

	testCases := []struct {
		name    string
		payload []byte
	}{
		{"Small payload", []byte("Hello")},
		{"Medium payload", []byte("This is a medium size payload for testing QUIC obfuscation")},
		{"Large payload", make([]byte, 1400)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Генерируем DCID
			dcid, err := GenerateQuicConnectionID()
			if err != nil {
				t.Fatalf("GenerateQuicConnectionID failed: %v", err)
			}

			// Создаем пакет
			packet, err := NewQuicProtectedPacket(dcid, tc.payload)
			if err != nil {
				t.Fatalf("NewQuicProtectedPacket failed: %v", err)
			}

			// Декодируем
			decoded, err := DecodeQuicProtectedPacket(packet)
			if err != nil {
				t.Fatalf("DecodeQuicProtectedPacket failed: %v", err)
			}

			// Сравниваем
			if !bytes.Equal(decoded, tc.payload) {
				t.Fatalf("Payload mismatch")
			}

			t.Logf("✅ %s: %d -> %d bytes", tc.name, len(tc.payload), len(packet))
		})
	}
}

func TestDecodeQuicShortHeaderErrors(t *testing.T) {
	// Тест на слишком короткий пакет
	shortPacket := make([]byte, 10)
	_, err := DecodeQuicShortHeader(shortPacket)
	if err == nil {
		t.Fatal("Expected error for short packet, got nil")
	}
	t.Logf("✅ Short packet error: %v", err)

	// Тест на неправильный первый байт (длинный заголовок)
	longHeaderPacket := make([]byte, 13)
	longHeaderPacket[0] = 0x80 // HeaderForm = 1
	_, err = DecodeQuicShortHeader(longHeaderPacket)
	if err == nil {
		t.Fatal("Expected error for long header, got nil")
	}
	t.Logf("✅ Long header error: %v", err)
}
