package client

import (
	"io"
	"net"
	"sync/atomic"
	"time"

	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/internal/tun"
	"github.com/PolinaSvet/vpn/pkg/logger"
)

// Client VPN клиент (платформозависимая обёртка)
type Client struct {
	core   *CoreVPN
	stream *DataStream
	tun    io.ReadWriteCloser
	config *Config
	log    logger.Logger
	done   chan struct{}
}

// Config конфигурация клиента
type Config struct {
	ServerAddr      string
	TunName         string
	TunIP           string
	TunNetmask      string
	MTU             int
	RouteAllTraffic bool     // Добавляем поле
	DNSServers      []string // Добавляем поле для DNS
	ExcludedRoutes  []string // Добавляем поле для исключенных маршрутов
	CipherType      crypto.CipherType
	Password        string
	Log             logger.Logger
	StatsInterval   int // интервал вывода статистики в секундах (0 = отключено)
}

// GetUDPConnFD возвращает file descriptor UDP сокета
func (c *Client) GetUDPConnFD() int {
	if c.core == nil || c.core.udpConn == nil {
		return -1
	}
	file, err := c.core.udpConn.File()
	if err != nil {
		return -1
	}
	return int(file.Fd())
}

// NewClient создает новый VPN клиент (Linux версия)
func NewClient(cfg *Config) (*Client, error) {
	if cfg.Log == nil {
		cfg.Log = logger.DefaultLogger()
	}

	// Создаем TUN интерфейс
	tunCfg := &tun.Config{
		Name: cfg.TunName,
		MTU:  cfg.MTU,
	}

	tunIface, err := tun.NewTUN(tunCfg, cfg.Log)
	if err != nil {
		return nil, err
	}

	ip := net.ParseIP(cfg.TunIP)
	mask := net.CIDRMask(24, 32)
	if err := tunIface.SetIP(ip, mask); err != nil {
		tunIface.Close()
		return nil, err
	}

	cfg.Log.Infof("TUN интерфейс %s готов (IP: %s)", tunIface.Name(), tunIface.IP())

	return NewClientWithTun(cfg, tunIface)
}

// NewClientWithTun создает VPN клиент с готовым TUN интерфейсом (для Android)
func NewClientWithTun(cfg *Config, tunInterface io.ReadWriteCloser) (*Client, error) {
	if cfg.Log == nil {
		cfg.Log = logger.DefaultLogger()
	}

	core, err := NewCoreVPN(cfg)
	if err != nil {
		return nil, err
	}

	client := &Client{
		core:   core,
		config: cfg,
		log:    cfg.Log,
		tun:    tunInterface,
		done:   make(chan struct{}),
	}

	return client, nil
}

// Connect подключается к VPN серверу
func (c *Client) Connect() error {
	if err := c.core.Connect(); err != nil {
		return err
	}

	// Запускаем поток данных
	c.stream = NewDataStream(c.core, c.tun)
	c.stream.Start()

	// Запускаем keepalive
	go c.core.checkConnection()

	// Запускаем статистику
	if c.config.StatsInterval > 0 {
		go c.printStats()
	}

	return nil
}

// Close закрывает соединение
func (c *Client) Close() error {
	if c.stream != nil {
		c.stream.Close()
	}
	c.core.Close()
	if c.tun != nil {
		c.tun.Close()
	}
	return nil
}

// printStats периодически выводит статистику
func (c *Client) printStats() {
	ticker := time.NewTicker(time.Duration(c.config.StatsInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			c.log.Infof("📊 Статистика: отправлено %d пакетов, получено %d пакетов, ошибок: %d",
				atomic.LoadUint64(&c.core.packetsSent),
				atomic.LoadUint64(&c.core.packetsReceived),
				atomic.LoadUint64(&c.core.errorsCount))
		}
	}
}
