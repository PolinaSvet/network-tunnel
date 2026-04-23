//go:build !linux

package tun

import (
	"fmt"
	"net"
	"runtime"

	"github.com/PolinaSvet/vpn/pkg/logger"
)

// OtherTUN реализация для неподдерживаемых ОС
type OtherTUN struct {
	name   string
	isOpen bool
	log    logger.Logger
}

// NewTUN создает TUN интерфейс для неподдерживаемых ОС
func NewTUN(cfg *Config, log logger.Logger) (Interface, error) {
	return nil, fmt.Errorf("TUN не поддерживается на %s", runtime.GOOS)
}

// Read заглушка
func (t *OtherTUN) Read(buf []byte) (int, error) {
	return 0, fmt.Errorf("не реализовано")
}

// Write заглушка
func (t *OtherTUN) Write(buf []byte) (int, error) {
	return 0, fmt.Errorf("не реализовано")
}

// Close заглушка
func (t *OtherTUN) Close() error {
	return nil
}

// Name возвращает имя
func (t *OtherTUN) Name() string {
	return t.name
}

// MTU возвращает MTU
func (t *OtherTUN) MTU() int {
	return 1500
}

// IP возвращает IP
func (t *OtherTUN) IP() net.IP {
	return nil
}

// SetIP заглушка
func (t *OtherTUN) SetIP(ip net.IP, netmask net.IPMask) error {
	return fmt.Errorf("не реализовано")
}

// IsOpen возвращает статус
func (t *OtherTUN) IsOpen() bool {
	return t.isOpen
}
