package client

import (
	"io"
	"sync/atomic"

	"github.com/PolinaSvet/vpn/internal/obfuscation"
	"github.com/PolinaSvet/vpn/internal/tunnel"
	"github.com/PolinaSvet/vpn/pkg/logger"
)

// DataStream управляет потоком данных между TUN и UDP
type DataStream struct {
	core *CoreVPN
	tun  io.ReadWriteCloser
	log  logger.Logger
	done chan struct{}

	// Статистика
	packetsSent     uint64
	packetsReceived uint64
	bytesSent       uint64
	bytesReceived   uint64
	errorsCount     uint64
}

// NewDataStream создает новый поток данных
func NewDataStream(core *CoreVPN, tun io.ReadWriteCloser) *DataStream {
	return &DataStream{
		core: core,
		tun:  tun,
		log:  core.log,
		done: make(chan struct{}),
	}
}

// Start запускает обработку данных
func (s *DataStream) Start() {
	go s.handleTUNToUDP()
	go s.handleUDPToTUN()
}

// Close закрывает поток
func (s *DataStream) Close() error {
	close(s.done)
	return nil
}

// handleTUNToUDP читает из TUN и отправляет в UDP
func (s *DataStream) handleTUNToUDP() {
	buf := make([]byte, 65536)
	packetCounter := 0

	for {
		select {
		case <-s.done:
			return
		default:
			n, err := s.tun.Read(buf)
			if err != nil {
				continue
			}

			atomic.AddUint64(&s.packetsSent, 1)
			atomic.AddUint64(&s.bytesSent, uint64(n))
			packetCounter++
			s.log.Debugf("📤 [%d] Получено из TUN (%d байт)", packetCounter, n)

			packet := tunnel.NewDataPacket(buf[:n])
			encoded, err := packet.Encode()
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка кодирования: %v", err)
				continue
			}

			encrypted, err := s.core.cipher.Encrypt(encoded)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка шифрования: %v", err)
				continue
			}

			var finalData []byte
			if len(encrypted) > 50 {
				simplePacket := obfuscation.NewSimplePacket(encrypted)
				obfuscatedData, err := simplePacket.Encode()
				if err != nil {
					atomic.AddUint64(&s.errorsCount, 1)
					s.log.Errorf("Ошибка обфускации: %v", err)
					continue
				}

				paddingCfg := obfuscation.PaddingConfig{
					Enabled:     true,
					MinPadding:  0,
					MaxPadding:  256,
					Probability: 0.7,
				}
				finalData, err = obfuscation.AddRandomPadding(obfuscatedData, paddingCfg)
				if err != nil {
					atomic.AddUint64(&s.errorsCount, 1)
					s.log.Errorf("Ошибка padding: %v", err)
					continue
				}
			} else {
				finalData = encrypted
			}

			_, err = s.core.udpConn.Write(finalData)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка отправки: %v", err)
			} else {
				s.log.Debugf("✅ Отправлено серверу (%d байт)", len(finalData))
			}
		}
	}
}

// handleUDPToTUN читает из UDP и отправляет в TUN
func (s *DataStream) handleUDPToTUN() {
	buf := make([]byte, 65536)

	for {
		select {
		case <-s.done:
			return
		default:
			n, err := s.core.udpConn.Read(buf)
			if err != nil {
				continue
			}

			var encrypted []byte
			simplePacket, err := obfuscation.DecodeSimplePacket(buf[:n])
			if err == nil {
				encrypted = simplePacket.Payload
				s.log.Debugf("🔓 Деобфусцирован: %d -> %d байт", n, len(encrypted))
			} else {
				encrypted = buf[:n]
			}

			decrypted, err := s.core.cipher.Decrypt(encrypted)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка расшифровки: %v", err)
				continue
			}

			packet, err := tunnel.Decode(decrypted)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка декодирования: %v", err)
				continue
			}

			atomic.AddUint64(&s.packetsReceived, 1)
			atomic.AddUint64(&s.bytesReceived, uint64(len(packet.Data)))
			s.log.Debugf("📥 Получено от сервера (%d байт)", len(packet.Data))

			if _, err := s.tun.Write(packet.Data); err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка записи в TUN: %v", err)
			}
		}
	}
}
