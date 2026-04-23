//go:build linux

package tun

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync"

	"github.com/PolinaSvet/vpn/pkg/logger"
	"github.com/songgao/water"
)

// LinuxTUN реализация TUN интерфейса для Linux
type LinuxTUN struct {
	iface   *water.Interface
	name    string
	mtu     int
	ip      net.IP
	netmask net.IPMask
	isOpen  bool
	mu      sync.RWMutex
	log     logger.Logger
}

// NewTUN создает новый TUN интерфейс
func NewTUN(cfg *Config, log logger.Logger) (Interface, error) {
	if log == nil {
		log = logger.DefaultLogger()
	}

	// Конфигурация water
	waterCfg := water.Config{
		DeviceType: water.TUN,
	}

	// Устанавливаем имя интерфейса, если указано
	if cfg.Name != "" {
		waterCfg.Name = cfg.Name
	}

	// Создаем TUN интерфейс
	iface, err := water.New(waterCfg)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания TUN интерфейса: %w", err)
	}

	tun := &LinuxTUN{
		iface:  iface,
		name:   iface.Name(),
		mtu:    cfg.MTU,
		isOpen: true,
		log:    log,
	}

	// Устанавливаем MTU если указан
	if cfg.MTU > 0 {
		if err := tun.setMTU(cfg.MTU); err != nil {
			tun.Close()
			return nil, fmt.Errorf("ошибка установки MTU: %w", err)
		}
	}

	log.WithFields(map[string]interface{}{
		"interface": tun.name,
		"mtu":       tun.mtu,
	}).Debug("TUN интерфейс создан")

	return tun, nil
}

// Read читает IP пакет из TUN устройства
func (t *LinuxTUN) Read(buf []byte) (int, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.isOpen {
		return 0, os.ErrClosed
	}

	n, err := t.iface.Read(buf)
	if err != nil {
		return 0, fmt.Errorf("ошибка чтения из TUN: %w", err)
	}

	// Для отладки: логируем первые пакеты
	if t.log != nil && n > 0 {
		// Определяем тип пакета по первому байту IP заголовка
		packetType := "UNKNOWN"
		if n > 0 {
			version := (buf[0] >> 4) & 0x0F
			if version == 4 {
				packetType = "IPv4"
			} else if version == 6 {
				packetType = "IPv6"
			}
		}

		t.log.WithFields(map[string]interface{}{
			"interface": t.name,
			"size":      n,
			"type":      packetType,
		}).Debug("Пакет прочитан из TUN")
	}

	return n, nil
}

// Write записывает IP пакет в TUN устройство
func (t *LinuxTUN) Write(buf []byte) (int, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.isOpen {
		return 0, os.ErrClosed
	}

	n, err := t.iface.Write(buf)
	if err != nil {
		return 0, fmt.Errorf("ошибка записи в TUN: %w", err)
	}

	// Для отладки: логируем записанные пакеты
	if t.log != nil && n > 0 {
		t.log.WithFields(map[string]interface{}{
			"interface": t.name,
			"size":      n,
		}).Debug("Пакет записан в TUN")
	}

	return n, nil
}

// Close закрывает TUN интерфейс
func (t *LinuxTUN) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isOpen {
		return nil
	}

	t.isOpen = false

	if err := t.iface.Close(); err != nil {
		return fmt.Errorf("ошибка закрытия TUN интерфейса: %w", err)
	}

	t.log.WithField("interface", t.name).Debug("TUN интерфейс закрыт")
	return nil
}

// Name возвращает имя интерфейса
func (t *LinuxTUN) Name() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.name
}

// MTU возвращает MTU интерфейса
func (t *LinuxTUN) MTU() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.mtu
}

// IP возвращает IP адрес интерфейса
func (t *LinuxTUN) IP() net.IP {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.ip
}

// SetIP устанавливает IP адрес интерфейса (с поддержкой IPv6)
func (t *LinuxTUN) SetIP(ip net.IP, netmask net.IPMask) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isOpen {
		return os.ErrClosed
	}

	// Определяем версию IP
	isIPv6 := ip.To4() == nil

	// Формируем CIDR
	cidr := fmt.Sprintf("%s/%d", ip.String(), netmaskBits(netmask))

	t.log.WithFields(map[string]interface{}{
		"interface": t.name,
		"cidr":      cidr,
		"is_ipv6":   isIPv6,
	}).Debug("Установка IP адреса")

	// Для IPv6 включаем поддержку
	if isIPv6 {
		enableIPv6Cmd := exec.Command("sysctl", "-w", fmt.Sprintf("net.ipv6.conf.%s.disable_ipv6=0", t.name))
		enableIPv6Cmd.Run()
	}

	// Сначала поднимаем интерфейс
	upCmd := exec.Command("ip", "link", "set", t.name, "up")
	if err := upCmd.Run(); err != nil {
		upCmd = exec.Command("ifconfig", t.name, "up")
		if err := upCmd.Run(); err != nil {
			return fmt.Errorf("ошибка поднятия интерфейса: %w", err)
		}
	}

	// Очищаем старые IP адреса
	flushCmd := exec.Command("ip", "addr", "flush", "dev", t.name)
	flushCmd.Run()

	// Добавляем новый IP
	var cmd *exec.Cmd
	if isIPv6 {
		cmd = exec.Command("ip", "-6", "addr", "add", cidr, "dev", t.name)
	} else {
		cmd = exec.Command("ip", "-4", "addr", "add", cidr, "dev", t.name)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		// Пробуем ifconfig для IPv4
		if !isIPv6 {
			cmd = exec.Command("ifconfig", t.name, ip.String(), "netmask", ipMaskToString(netmask))
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("ошибка установки IP адреса: %w (output: %s)", err, output)
			}
		} else {
			return fmt.Errorf("ошибка установки IPv6 адреса: %w (output: %s)", err, output)
		}
	}

	// Убеждаемся, что интерфейс поднят
	upCmd = exec.Command("ip", "link", "set", t.name, "up")
	upCmd.Run()

	t.ip = ip
	t.netmask = netmask

	t.log.WithFields(map[string]interface{}{
		"interface": t.name,
		"ip":        ip.String(),
		"netmask":   ipMaskToString(netmask),
		"is_ipv6":   isIPv6,
	}).Info("IP адрес установлен")

	return nil
}

// IsOpen проверяет, открыт ли интерфейс
func (t *LinuxTUN) IsOpen() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.isOpen
}

// setMTU устанавливает MTU интерфейса
func (t *LinuxTUN) setMTU(mtu int) error {
	cmd := exec.Command("ip", "link", "set", t.name, "mtu", fmt.Sprintf("%d", mtu))
	if err := cmd.Run(); err != nil {
		// Пробуем ifconfig как fallback
		cmd = exec.Command("ifconfig", t.name, "mtu", fmt.Sprintf("%d", mtu))
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	t.mtu = mtu
	return nil
}

// netmaskBits преобразует netmask в количество бит
func netmaskBits(mask net.IPMask) int {
	ones, _ := mask.Size()
	return ones
}

// ipMaskToString преобразует netmask в строку для ifconfig
func ipMaskToString(mask net.IPMask) string {
	return net.IP(mask).String()
}
