package client

import (
	"crypto/rand"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"crypto/sha256"

	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/internal/tunnel"
	"github.com/PolinaSvet/vpn/pkg/logger"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/pbkdf2"
)

// CoreVPN — ядро VPN, не зависящее от платформы
type CoreVPN struct {
	config  *Config
	log     logger.Logger
	udpConn *net.UDPConn
	cipher  crypto.Cipher
	done    chan struct{}

	// Статистика
	packetsSent     uint64
	packetsReceived uint64
	bytesSent       uint64
	bytesReceived   uint64
	errorsCount     uint64
}

// NewCoreVPN создает ядро VPN
func NewCoreVPN(cfg *Config) (*CoreVPN, error) {
	if cfg.Log == nil {
		cfg.Log = logger.DefaultLogger()
	}

	return &CoreVPN{
		config: cfg,
		log:    cfg.Log,
		done:   make(chan struct{}),
	}, nil
}

// Connect подключается к VPN серверу (UDP + handshake)
func (c *CoreVPN) Connect() error {
	addr, err := net.ResolveUDPAddr("udp", c.config.ServerAddr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга адреса сервера: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("ошибка подключения к серверу: %w", err)
	}
	c.udpConn = conn

	if err := c.handshake(); err != nil {
		conn.Close()
		return fmt.Errorf("ошибка рукопожатия: %w", err)
	}

	c.log.Info("✅ Установлено защищенное соединение с сервером")
	return nil
}

// handshake выполняет рукопожатие с сервером
func (c *CoreVPN) handshake() error {
	ephemeralPublic, ephemeralPrivate, err := generateKeyPair()
	if err != nil {
		return fmt.Errorf("ошибка генерации ключей: %w", err)
	}
	c.log.Debugf("Эфемерный публичный ключ клиента: %x", ephemeralPublic[:8])

	handshakePacket := tunnel.NewHandshakePacket(ephemeralPublic[:])
	encoded, err := handshakePacket.Encode()
	if err != nil {
		return err
	}

	if _, err := c.udpConn.Write(encoded); err != nil {
		return fmt.Errorf("ошибка отправки handshake: %w", err)
	}
	c.log.Debug("Отправлен публичный ключ серверу")

	buf := make([]byte, 65536)
	n, err := c.udpConn.Read(buf)
	if err != nil {
		return fmt.Errorf("ошибка получения handshake: %w", err)
	}

	packet, err := tunnel.Decode(buf[:n])
	if err != nil {
		return err
	}

	if packet.Type != tunnel.TypeHandshake {
		return fmt.Errorf("ожидался handshake, получен тип %d", packet.Type)
	}

	if len(packet.Data) < 32 {
		return fmt.Errorf("неверный формат handshake")
	}

	var serverPublic [32]byte
	copy(serverPublic[:], packet.Data[:32])
	c.log.Debugf("Публичный ключ сервера: %x", serverPublic[:8])

	sharedSecret := computeSharedSecret(&serverPublic, &ephemeralPrivate)
	c.log.Debugf("Общий секрет: %x", sharedSecret[:8])

	sessionKey := deriveSessionKey(sharedSecret[:], []byte(c.config.Password))
	c.log.Infof("🔑 Сессионный ключ (первые 8 байт): %x", sessionKey[:8])

	cipher, err := crypto.NewCipher(c.config.CipherType, sessionKey)
	if err != nil {
		return err
	}
	c.cipher = cipher

	return nil
}

// Close закрывает соединение
func (c *CoreVPN) Close() error {
	c.log.Info("Закрытие VPN клиента...")
	close(c.done)
	if c.udpConn != nil {
		c.udpConn.Close()
	}
	return nil
}

// generateKeyPair генерирует ключевую пару X25519
func generateKeyPair() ([32]byte, [32]byte, error) {
	var public, private [32]byte
	if _, err := rand.Read(private[:]); err != nil {
		return public, private, err
	}
	curve25519.ScalarBaseMult(&public, &private)
	return public, private, nil
}

// computeSharedSecret вычисляет общий секрет
func computeSharedSecret(public, private *[32]byte) [32]byte {
	var secret [32]byte
	curve25519.ScalarMult(&secret, private, public)
	return secret
}

// deriveSessionKey выводит сессионный ключ
func deriveSessionKey(sharedSecret []byte, password []byte) []byte {
	salt := make([]byte, 32)
	copy(salt, sharedSecret[:16])
	key := pbkdf2.Key(password, salt, 4096, 32, sha256.New)
	return key
}

// checkConnection отправляет keepalive пакеты
func (c *CoreVPN) checkConnection() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			keepalive := tunnel.NewKeepAlivePacket()
			encoded, _ := keepalive.Encode()
			encrypted, _ := c.cipher.Encrypt(encoded)
			if _, err := c.udpConn.Write(encrypted); err != nil {
				atomic.AddUint64(&c.errorsCount, 1)
				c.log.Warnf("Keepalive ошибка: %v", err)
			} else {
				c.log.Debug("Keepalive отправлен")
			}
		}
	}
}
