// vpn/vpn-project/internal/server/server.go
package server

import (
	"crypto/rand"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"crypto/sha256"

	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/internal/obfuscation"
	"github.com/PolinaSvet/vpn/internal/tun"
	"github.com/PolinaSvet/vpn/internal/tunnel"
	"github.com/PolinaSvet/vpn/pkg/logger"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/pbkdf2"
)

// Server VPN сервер
type Server struct {
	config    *Config
	log       logger.Logger
	tun       tun.Interface
	clients   map[string]*ClientSession
	clientsMu sync.RWMutex
	done      chan struct{}

	// Статистика
	packetsSent     uint64
	packetsReceived uint64
	bytesSent       uint64
	bytesReceived   uint64
	errorsCount     uint64
}

// ClientSession сессия клиента
type ClientSession struct {
	ID          string
	Addr        *net.UDPAddr
	TunIP       net.IP
	ConnectedAt time.Time
	LastSeen    time.Time
	BytesIn     uint64
	BytesOut    uint64
	Cipher      crypto.Cipher
}

// Config конфигурация сервера
type Config struct {
	Listen        string
	TunName       string
	TunIP         string
	TunNetmask    string
	MTU           int
	CipherType    crypto.CipherType
	Password      string
	Log           logger.Logger
	AllowedCIDRs  []string // Список разрешенных IP/CIDR
	IdleTimeout   int      // Таймаут бездействия клиента (секунды)
	StatsInterval int      // Интервал вывода статистики (секунды)
}

// NewServer создает новый VPN сервер
func NewServer(cfg *Config) (*Server, error) {
	if cfg.Log == nil {
		cfg.Log = logger.DefaultLogger()
	}

	tunCfg := &tun.Config{
		Name: cfg.TunName,
		MTU:  cfg.MTU,
	}

	tunIface, err := tun.NewTUN(tunCfg, cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания TUN: %w", err)
	}

	ip := net.ParseIP(cfg.TunIP)
	mask := net.CIDRMask(24, 32)
	if err := tunIface.SetIP(ip, mask); err != nil {
		tunIface.Close()
		return nil, fmt.Errorf("ошибка установки IP: %w", err)
	}

	cfg.Log.Infof("TUN интерфейс %s готов (IP: %s)", tunIface.Name(), tunIface.IP())

	server := &Server{
		config:  cfg,
		log:     cfg.Log,
		tun:     tunIface,
		clients: make(map[string]*ClientSession),
		done:    make(chan struct{}),
	}

	// Запускаем статистику
	if cfg.StatsInterval > 0 {
		go server.printStats()
	} else {
		cfg.Log.Info("Статистика отключена")
	}

	// Запускаем проверку idle клиентов
	if cfg.IdleTimeout > 0 {
		go server.checkIdleClients()
	}

	return server, nil
}

// Run запускает сервер
func (s *Server) Run() error {
	addr, err := net.ResolveUDPAddr("udp", s.config.Listen)
	if err != nil {
		return fmt.Errorf("ошибка парсинга адреса: %w", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("ошибка создания UDP сокета: %w", err)
	}
	defer conn.Close()

	s.log.Infof("UDP сервер запущен на %s", s.config.Listen)
	if len(s.config.AllowedCIDRs) > 0 {
		s.log.Infof("Разрешенные CIDR: %v", s.config.AllowedCIDRs)
	}

	// Канал для завершения
	done := make(chan struct{})

	s.log.Info("UDP сервер запущен на %s", s.config.Listen)

	s.log.Info("Запуск handleUDP горутины")
	go s.handleUDP(conn, done)

	s.log.Info("Запуск handleTUNToUDP горутины")
	go s.handleTUNToUDP(conn, done)

	s.log.Info("✅ VPN сервер запущен")
	s.log.Info("Ожидание подключения клиентов...")

	// Ожидание сигнала завершения
	<-s.done
	close(done)

	s.log.Info("Остановка сервера...")
	return nil

}

// handleHandshake обрабатывает рукопожатие нового клиента
func (s *Server) handleHandshake(conn *net.UDPConn, clientAddr *net.UDPAddr, data []byte) {
	s.log.Infof("🤝 Новое подключение от %s", clientAddr)

	// Проверяем, что это пакет рукопожатия
	packet, err := tunnel.Decode(data)
	if err != nil {
		s.log.Errorf("Ошибка декодирования: %v", err)
		return
	}

	if packet.Type != tunnel.TypeHandshake {
		s.log.Errorf("Ожидался handshake, получен тип %d", packet.Type)
		return
	}

	// Извлекаем публичный ключ клиента
	if len(packet.Data) < 32 {
		s.log.Error("Неверный формат handshake")
		return
	}

	var clientPublic [32]byte
	copy(clientPublic[:], packet.Data[:32])
	s.log.Debugf("Публичный ключ клиента: %x", clientPublic[:8])

	// Генерируем эфемерный ключ сервера
	ephemeralPublic, ephemeralPrivate, err := generateKeyPair()
	if err != nil {
		s.log.Errorf("Ошибка генерации ключей: %v", err)
		return
	}
	s.log.Debugf("Эфемерный публичный ключ сервера: %x", ephemeralPublic[:8])

	// Вычисляем общий секрет
	sharedSecret := computeSharedSecret(&clientPublic, &ephemeralPrivate)
	s.log.Debugf("Общий секрет: %x", sharedSecret[:8])

	// Генерируем сессионный ключ
	sessionKey := deriveSessionKey(sharedSecret[:], []byte(s.config.Password))
	s.log.Infof("🔑 Сессионный ключ: %x", sessionKey[:8])

	// Создаем шифр
	cipher, err := crypto.NewCipher(s.config.CipherType, sessionKey)
	if err != nil {
		s.log.Errorf("Ошибка создания шифра: %v", err)
		return
	}

	// Отправляем свой публичный ключ клиенту
	response := tunnel.NewHandshakePacket(ephemeralPublic[:])
	encoded, _ := response.Encode()

	if _, err := conn.WriteToUDP(encoded, clientAddr); err != nil {
		s.log.Errorf("Ошибка отправки handshake: %v", err)
		return
	}
	s.log.Debug("Отправлен публичный ключ сервера")

	// ========== ИСПРАВЛЕННЫЙ БЛОК ==========
	// Удаляем старую сессию с таким же IP (если есть)
	s.clientsMu.Lock()

	// Находим и удаляем старую сессию по IP (без порта)
	var oldKey string
	for key, client := range s.clients {
		if client.Addr.IP.Equal(clientAddr.IP) {
			oldKey = key
			break
		}
	}
	if oldKey != "" {
		delete(s.clients, oldKey)
		s.log.Infof("🔄 Удалена старая сессия для IP %s", clientAddr.IP)
	}

	// Получаем свободный VPN IP
	clientIP := s.getNextClientIP()

	// Создаем новую сессию
	s.clients[clientAddr.String()] = &ClientSession{
		ID:          clientAddr.String(),
		Addr:        clientAddr,
		TunIP:       clientIP,
		ConnectedAt: time.Now(),
		LastSeen:    time.Now(),
		Cipher:      cipher,
	}
	s.clientsMu.Unlock()
	// ======================================

	s.log.Infof("✅ Клиент %s подключен, VPN IP: %s", clientAddr, clientIP)
	s.log.Infof("Всего клиентов: %d", len(s.clients))
}

// getNextClientIP возвращает следующий свободный IP для клиента
// ВНИМАНИЕ: вызывать ТОЛЬКО когда уже взят Lock или RLock!
func (s *Server) getNextClientIP() net.IP {
	// НЕ вызываем Lock здесь, так как он уже взят вызывающей функцией
	nextIP := net.ParseIP("10.99.99.2")

	for {
		found := false
		for _, client := range s.clients {
			if client.TunIP.Equal(nextIP) {
				found = true
				break
			}
		}
		if !found {
			return nextIP
		}
		ipBytes := nextIP.To4()
		ipBytes[3]++
		nextIP = ipBytes
	}
}

// Stop останавливает сервер
func (s *Server) Stop() {
	close(s.done)
	s.tun.Close()
	s.log.Info("Сервер остановлен")

	// Выводим финальную статистику
	s.log.Infof("📊 Финальная статистика: отправлено %d пакетов, получено %d пакетов, ошибок: %d",
		atomic.LoadUint64(&s.packetsSent),
		atomic.LoadUint64(&s.packetsReceived),
		atomic.LoadUint64(&s.errorsCount))
}

// generateKeyPair генерирует ключевую пару X25519
func generateKeyPair() ([32]byte, [32]byte, error) {
	var public, private [32]byte

	// Генерируем случайный приватный ключ
	if _, err := rand.Read(private[:]); err != nil {
		return public, private, err
	}

	// Вычисляем публичный ключ (curve25519.ScalarBaseMult)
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

// printStats периодически выводит статистику
func (s *Server) printStats() {
	ticker := time.NewTicker(time.Duration(s.config.StatsInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			sent := atomic.LoadUint64(&s.packetsSent)
			recv := atomic.LoadUint64(&s.packetsReceived)
			bytesOut := atomic.LoadUint64(&s.bytesSent)
			bytesIn := atomic.LoadUint64(&s.bytesReceived)
			errors := atomic.LoadUint64(&s.errorsCount)

			s.clientsMu.RLock()
			clientCount := len(s.clients)
			s.clientsMu.RUnlock()

			s.log.Infof("📊 Статистика: клиентов: %d, отправлено %d пакетов (%d байт), получено %d пакетов (%d байт), ошибок: %d",
				clientCount, sent, bytesOut, recv, bytesIn, errors)
		}
	}
}

// checkIdleClients проверяет и удаляет неактивных клиентов
func (s *Server) checkIdleClients() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			now := time.Now()
			timeout := time.Duration(s.config.IdleTimeout) * time.Second

			s.clientsMu.Lock()
			for addr, client := range s.clients {
				if now.Sub(client.LastSeen) > timeout {
					s.log.Infof("🗑️ Клиент %s отключен по таймауту", addr)
					delete(s.clients, addr)
				}
			}
			s.clientsMu.Unlock()
		}
	}
}

// isIPAllowed проверяет, разрешен ли IP клиента
func (s *Server) isIPAllowed(clientIP net.IP) bool {
	if len(s.config.AllowedCIDRs) == 0 {
		return true
	}

	for _, cidr := range s.config.AllowedCIDRs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			s.log.Warnf("Неверный CIDR: %s", cidr)
			continue
		}
		if ipNet.Contains(clientIP) {
			return true
		}
	}
	return false
}

// =========================================================================================
// handleUDP обрабатывает входящие UDP пакеты
func (s *Server) handleUDP(conn *net.UDPConn, done chan struct{}) {
	buf := make([]byte, 65536)
	packetCounter := 0

	for {
		select {
		case <-done:
			return
		default:
			n, clientAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}

			packetCounter++
			s.log.Debugf("📥 [%d] Получен UDP пакет от %s, размер %d байт", packetCounter, clientAddr, n)

			atomic.AddUint64(&s.packetsReceived, 1)
			atomic.AddUint64(&s.bytesReceived, uint64(n))

			// Проверка разрешения IP
			if !s.isIPAllowed(clientAddr.IP) {
				s.log.Warnf("❌ Отклонено подключение от %s", clientAddr.IP)
				continue
			}

			// Проверяем, есть ли сессия для этого клиента
			s.clientsMu.RLock()
			session, exists := s.clients[clientAddr.String()]
			s.clientsMu.RUnlock()

			s.log.Debugf("Клиент %s существует: %v, сессия: %v", clientAddr, exists, session != nil) // Добавьте эту строку

			if !exists {
				s.log.Infof("Новый клиент, выполняем рукопожатие")
				go s.handleHandshake(conn, clientAddr, buf[:n])
				continue
			}

			session.LastSeen = time.Now()

			// Деобфускация
			var encrypted []byte
			simplePacket, err := obfuscation.DecodeSimplePacket(buf[:n])
			if err == nil {
				encrypted = simplePacket.Payload
				s.log.Debugf("🔓 Деобфусцирован: %d -> %d байт", n, len(encrypted))
			} else {
				encrypted = buf[:n]
			}

			decrypted, err := session.Cipher.Decrypt(encrypted)
			//decrypted, err := session.Cipher.Decrypt(buf[:n])
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("❌ Ошибка расшифровки: %v", err)
				continue
			}

			s.log.Debugf("✅ Успешно расшифровано %d байт", len(decrypted))

			// Декодируем пакет
			packet, err := tunnel.Decode(decrypted)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка декодирования: %v", err)
				continue
			}

			s.log.Debugf("Получен пакет типа %d, размер данных %d", packet.Type, len(packet.Data))

			session.BytesIn += uint64(len(packet.Data))

			// ========== ИСПРАВЛЕНИЕ ==========
			// Пропускаем keepalive пакеты (не записываем в TUN)
			if packet.Type == tunnel.TypeKeepAlive {
				s.log.Debug("Получен KeepAlive пакет, TUN не задействован")
				continue
			}
			// =================================

			// Отправляем данные в TUN только если есть данные
			if len(packet.Data) > 0 {
				if _, err := s.tun.Write(packet.Data); err != nil {
					atomic.AddUint64(&s.errorsCount, 1)
					s.log.Errorf("Ошибка записи в TUN: %v", err)
				} else {
					s.log.Debugf("✅ Данные записаны в TUN")
				}
			} else {
				s.log.Debug("Пустой пакет (KeepAlive), пропускаем запись в TUN")
			}

		}
	}
}

// =========================================================================================

// handleTUNToUDP читает пакеты из TUN и отправляет клиентам
func (s *Server) handleTUNToUDP(conn *net.UDPConn, done chan struct{}) {
	s.log.Info("🚀 handleTUNToUDP: горутина запущена")
	buf := make([]byte, 65536)

	for {
		select {
		case <-done:
			s.log.Info("handleTUNToUDP: получен сигнал завершения")
			return
		default:
			s.log.Debug("handleTUNToUDP: ожидание чтения из TUN...")
			n, err := s.tun.Read(buf)
			if err != nil {
				s.log.Errorf("handleTUNToUDP: ошибка чтения из TUN: %v", err)
				continue
			}
			s.log.Debugf("handleTUNToUDP: прочитано %d байт из TUN", n)

			if n < 20 {
				continue
			}

			// Определяем версию IP
			version := (buf[0] >> 4) & 0x0F
			var dstIP net.IP
			if version == 4 {
				// Для IPv4, destination IP находится в байтах 16-19
				dstIP = net.IP(buf[16:20])
			} else if version == 6 {
				// Для IPv6, destination IP находится в байтах 24-39
				if n >= 40 {
					dstIP = net.IP(buf[24:40])
				} else {
					continue
				}
			} else {
				continue
			}

			s.log.Debugf("📤 TUN -> UDP: пакет для %s, размер %d байт", dstIP, n)

			s.clientsMu.RLock()
			var targetSession *ClientSession
			for _, session := range s.clients {
				if session.TunIP.Equal(dstIP) {
					targetSession = session
					break
				}
			}
			s.clientsMu.RUnlock()

			if targetSession == nil {
				s.log.Debugf("Не найден клиент для IP %s", dstIP)
				continue
			}

			targetSession.LastSeen = time.Now()
			targetSession.BytesOut += uint64(n)
			atomic.AddUint64(&s.packetsSent, 1)
			atomic.AddUint64(&s.bytesSent, uint64(n))

			// Создаем пакет
			packet := tunnel.NewDataPacket(buf[:n])
			encoded, err := packet.Encode()
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка кодирования: %v", err)
				continue
			}

			// Шифруем
			encrypted, err := targetSession.Cipher.Encrypt(encoded)
			if err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка шифрования: %v", err)
				continue
			}

			// ---
			var finalData []byte

			// Обфускация
			if len(encrypted) > 50 {
				simplePacket := obfuscation.NewSimplePacket(encrypted)
				finalData, err = simplePacket.Encode()
				if err != nil {
					atomic.AddUint64(&s.errorsCount, 1)
					s.log.Errorf("Ошибка обфускации: %v", err)
					continue
				}
				s.log.Debugf("🔐 Обфусцирован: %d -> %d байт", len(encrypted), len(finalData))
			} else {
				finalData = encrypted
			}

			// Отправляем клиенту
			if _, err := conn.WriteToUDP(finalData, targetSession.Addr); err != nil {
				//if _, err := conn.WriteToUDP(encrypted, targetSession.Addr); err != nil {
				atomic.AddUint64(&s.errorsCount, 1)
				s.log.Errorf("Ошибка отправки клиенту: %v", err)
			} else {
				s.log.Debugf("✅ Отправлено клиенту %s (%d байт)", targetSession.Addr, len(encrypted))
				targetSession.BytesOut += uint64(n)
			}
		}
	}
}

// =========================================================================================
