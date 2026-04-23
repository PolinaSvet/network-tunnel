package tunnel

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/PolinaSvet/vpn/pkg/logger"
)

// UDPTunnel UDP туннель
type UDPTunnel struct {
	conn     *net.UDPConn
	addr     *net.UDPAddr
	recvChan chan []byte
	sendChan chan []byte
	done     chan struct{}
	wg       sync.WaitGroup
	log      logger.Logger
	isClient bool
}

// Config конфигурация UDP туннеля
type Config struct {
	LocalAddr  string // Локальный адрес для прослушивания (для сервера)
	RemoteAddr string // Удаленный адрес (для клиента)
	BufferSize int    // Размер буфера
}

// NewServerTunnel создает UDP туннель для сервера
func NewServerTunnel(cfg *Config, log logger.Logger) (*UDPTunnel, error) {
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

	bufferSize := cfg.BufferSize
	if bufferSize == 0 {
		bufferSize = 65536
	}

	tunnel := &UDPTunnel{
		conn:     conn,
		recvChan: make(chan []byte, 100),
		sendChan: make(chan []byte, 100),
		done:     make(chan struct{}),
		log:      log,
		isClient: false,
	}

	// Запускаем обработчики
	tunnel.wg.Add(2)
	go tunnel.readLoop()
	go tunnel.writeLoop()

	log.WithField("addr", cfg.LocalAddr).Info("UDP сервер запущен")

	return tunnel, nil
}

// NewClientTunnel создает UDP туннель для клиента
func NewClientTunnel(cfg *Config, log logger.Logger) (*UDPTunnel, error) {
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

	bufferSize := cfg.BufferSize
	if bufferSize == 0 {
		bufferSize = 65536
	}

	tunnel := &UDPTunnel{
		conn:     conn,
		addr:     remoteAddr,
		recvChan: make(chan []byte, 100),
		sendChan: make(chan []byte, 100),
		done:     make(chan struct{}),
		log:      log,
		isClient: true,
	}

	// Запускаем обработчики
	tunnel.wg.Add(2)
	go tunnel.readLoop()
	go tunnel.writeLoop()

	log.WithField("addr", cfg.RemoteAddr).Info("UDP клиент подключен")

	return tunnel, nil
}

// readLoop читает данные из UDP сокета
func (t *UDPTunnel) readLoop() {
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

			// Копируем данные
			data := make([]byte, n)
			copy(data, buf[:n])

			select {
			case t.recvChan <- data:
			case <-t.done:
				return
			}
		}
	}
}

// writeLoop отправляет данные в UDP сокет
func (t *UDPTunnel) writeLoop() {
	defer t.wg.Done()

	for {
		select {
		case <-t.done:
			return
		case data := <-t.sendChan:
			var err error
			if t.isClient {
				_, err = t.conn.Write(data)
			} else {
				_, err = t.conn.WriteToUDP(data, t.addr)
			}

			if err != nil {
				t.log.Errorf("Ошибка отправки UDP: %v", err)
			}
		}
	}
}

// Send отправляет данные
func (t *UDPTunnel) Send(data []byte) error {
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
func (t *UDPTunnel) Receive() ([]byte, error) {
	select {
	case data := <-t.recvChan:
		return data, nil
	case <-t.done:
		return nil, fmt.Errorf("туннель закрыт")
	}
}

// ReceiveWithTimeout получает данные с таймаутом
func (t *UDPTunnel) ReceiveWithTimeout(timeout time.Duration) ([]byte, error) {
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
func (t *UDPTunnel) Close() error {
	t.log.Info("Закрытие UDP туннеля")
	close(t.done)

	// Закрываем соединение
	if err := t.conn.Close(); err != nil {
		t.log.Errorf("Ошибка закрытия UDP соединения: %v", err)
	}

	// Ждем завершения горутин
	t.wg.Wait()

	// Закрываем каналы
	close(t.recvChan)
	close(t.sendChan)

	return nil
}

// RemoteAddr возвращает адрес удаленного узла
func (t *UDPTunnel) RemoteAddr() string {
	if t.addr != nil {
		return t.addr.String()
	}
	return ""
}

// LocalAddr возвращает локальный адрес
func (t *UDPTunnel) LocalAddr() string {
	return t.conn.LocalAddr().String()
}
