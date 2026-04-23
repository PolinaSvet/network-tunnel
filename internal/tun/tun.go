package tun

import (
	"io"
	"net"
)

// Interface определяет методы для работы с TUN устройством
type Interface interface {
	io.ReadWriteCloser

	// Name возвращает имя интерфейса (например, "tun0")
	Name() string

	// MTU возвращает Maximum Transmission Unit
	MTU() int

	// IP возвращает IP адрес интерфейса
	IP() net.IP

	// SetIP устанавливает IP адрес интерфейса
	SetIP(ip net.IP, netmask net.IPMask) error

	// IsOpen проверяет, открыт ли интерфейс
	IsOpen() bool
}

// Config конфигурация TUN устройства
type Config struct {
	Name    string // имя интерфейса (пустая строка = автоматически)
	MTU     int    // Maximum Transmission Unit
	Persist bool   // сохранять интерфейс после закрытия
}
