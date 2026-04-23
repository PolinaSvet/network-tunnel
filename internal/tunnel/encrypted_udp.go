package tunnel

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/pkg/logger"
)

// EncryptedUDPTunnel зашифрованный UDP туннель
type EncryptedUDPTunnel struct {
	conn     *net.UDPConn
	addr     *net.UDPAddr
	recvChan chan []byte
	sendChan chan []byte
	done     chan struct{}
	wg       sync.WaitGroup
	log      logger.Logger
	isClient bool
	cipher   crypto.Cipher
}

// EncryptedConfig конфигурация зашифрованного туннеля
type EncryptedConfig struct {
	LocalAddr  string            // Локальный адрес (для сервера)
	RemoteAddr string            // Удаленный адрес (для клиента)
	CipherType crypto.CipherType // Тип шифрования
	SessionKey []byte            // Ключ сессии (после рукопожатия)
	BufferSize int               // Размер буфера
}

// NewEncryptedServerTunnel создает зашифрованный UDP туннель для сервера
func NewEncryptedServerTunnel(cfg *EncryptedConfig, log logger.Logger) (*EncryptedUDPTunnel, error) {
	if log == nil {
		log = logger.DefaultLogger()
	}

	// Парсим локальный адрес
	localAddr, err := net.ResolveUDPAddr("udp", cfg.LocalAddr)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга локального адреса: %w", err)
	}

	// Создаем UDP соединение
	conn, err := net.ListenUDP("udp", localAddr)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания UDP сокета: %w", err)
	}

	// Создаем шифр
	cipher, err := crypto.NewCipher(cfg.CipherType, cfg.SessionKey)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("ошибка создания шифра: %w", err)
	}

	bufferSize := cfg.BufferSize
	if bufferSize == 0 {
		bufferSize = 65536
	}

	tunnel := &EncryptedUDPTunnel{
		conn:     conn,
		recvChan: make(chan []byte, 100),
		sendChan: make(chan []byte, 100),
		done:     make(chan struct{}),
		log:      log,
		isClient: false,
		cipher:   cipher,
	}

	// Запускаем обработчики
	tunnel.wg.Add(2)
	go tunnel.encryptedReadLoop()
	go tunnel.encryptedWriteLoop()

	log.WithFields(map[string]interface{}{
		"addr":   cfg.LocalAddr,
		"cipher": cfg.CipherType,
	}).Info("Зашифрованный UDP сервер запущен")

	return tunnel, nil
}

// NewEncryptedClientTunnel создает зашифрованный UDP туннель для клиента
func NewEncryptedClientTunnel(cfg *EncryptedConfig, log logger.Logger) (*EncryptedUDPTunnel, error) {
	if log == nil {
		log = logger.DefaultLogger()
	}

	// Парсим удаленный адрес
	remoteAddr, err := net.ResolveUDPAddr("udp", cfg.RemoteAddr)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга удаленного адреса: %w", err)
	}

	// Создаем UDP соединение
	conn, err := net.DialUDP("udp", nil, remoteAddr)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к серверу: %w", err)
	}

	// Создаем шифр
	cipher, err := crypto.NewCipher(cfg.CipherType, cfg.SessionKey)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("ошибка создания шифра: %w", err)
	}

	bufferSize := cfg.BufferSize
	if bufferSize == 0 {
		bufferSize = 65536
	}

	tunnel := &EncryptedUDPTunnel{
		conn:     conn,
		addr:     remoteAddr,
		recvChan: make(chan []byte, 100),
		sendChan: make(chan []byte, 100),
		done:     make(chan struct{}),
		log:      log,
		isClient: true,
		cipher:   cipher,
	}

	// Запускаем обработчики
	tunnel.wg.Add(2)
	go tunnel.encryptedReadLoop()
	go tunnel.encryptedWriteLoop()

	log.WithFields(map[string]interface{}{
		"addr":   cfg.RemoteAddr,
		"cipher": cfg.CipherType,
	}).Info("Зашифрованный UDP клиент подключен")

	return tunnel, nil
}

// encryptedReadLoop читает зашифрованные данные из UDP
func (t *EncryptedUDPTunnel) encryptedReadLoop() {
	defer t.wg.Done()

	buf := make([]byte, 65536)

	for {
		select {
		case <-t.done:
			return
		default:
			n, addr, err := t.conn.ReadFromUDP(buf)
			if err != nil {
				select {
				case <-t.done:
					return
				default:
					t.log.Errorf("Ошибка чтения UDP: %v", err)
					continue
				}
			}

			// Сохраняем адрес отправителя для сервера
			if !t.isClient {
				t.addr = addr
			}

			// Расшифровываем данные
			decrypted, err := t.cipher.Decrypt(buf[:n])
			if err != nil {
				t.log.Errorf("Ошибка расшифровки: %v", err)
				continue
			}

			// Декодируем пакет
			packet, err := Decode(decrypted)
			if err != nil {
				t.log.Errorf("Ошибка декодирования: %v", err)
				continue
			}

			// Передаем данные
			select {
			case t.recvChan <- packet.Data:
			case <-t.done:
				return
			}
		}
	}
}

// encryptedWriteLoop шифрует и отправляет данные
func (t *EncryptedUDPTunnel) encryptedWriteLoop() {
	defer t.wg.Done()

	for {
		select {
		case <-t.done:
			return
		case data := <-t.sendChan:
			// Создаем пакет
			packet := NewDataPacket(data)
			encoded, err := packet.Encode()
			if err != nil {
				t.log.Errorf("Ошибка кодирования: %v", err)
				continue
			}

			// Шифруем
			encrypted, err := t.cipher.Encrypt(encoded)
			if err != nil {
				t.log.Errorf("Ошибка шифрования: %v", err)
				continue
			}

			// Отправляем
			var err2 error
			if t.isClient {
				_, err2 = t.conn.Write(encrypted)
			} else {
				_, err2 = t.conn.WriteToUDP(encrypted, t.addr)
			}

			if err2 != nil {
				t.log.Errorf("Ошибка отправки UDP: %v", err2)
			}
		}
	}
}

// Send отправляет данные
func (t *EncryptedUDPTunnel) Send(data []byte) error {
	select {
	case t.sendChan <- data:
		return nil
	case <-t.done:
		return fmt.Errorf("туннель закрыт")
	default:
		return fmt.Errorf("канал отправки переполнен")
	}
}

// Receive получает данные
func (t *EncryptedUDPTunnel) Receive() ([]byte, error) {
	select {
	case data := <-t.recvChan:
		return data, nil
	case <-t.done:
		return nil, fmt.Errorf("туннель закрыт")
	}
}

// ReceiveWithTimeout получает данные с таймаутом
func (t *EncryptedUDPTunnel) ReceiveWithTimeout(timeout time.Duration) ([]byte, error) {
	select {
	case data := <-t.recvChan:
		return data, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("таймаут получения данных")
	case <-t.done:
		return nil, fmt.Errorf("туннель закрыт")
	}
}

// Close закрывает туннель
func (t *EncryptedUDPTunnel) Close() error {
	t.log.Info("Закрытие зашифрованного UDP туннеля")
	close(t.done)

	if err := t.conn.Close(); err != nil {
		t.log.Errorf("Ошибка закрытия UDP соединения: %v", err)
	}

	t.wg.Wait()

	close(t.recvChan)
	close(t.sendChan)

	return nil
}

// RemoteAddr возвращает адрес удаленного узла
func (t *EncryptedUDPTunnel) RemoteAddr() string {
	if t.addr != nil {
		return t.addr.String()
	}
	return ""
}

// LocalAddr возвращает локальный адрес
func (t *EncryptedUDPTunnel) LocalAddr() string {
	return t.conn.LocalAddr().String()
}
