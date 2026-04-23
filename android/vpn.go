// android/vpn.go

/*
cd ~/GO_PROJECT/vpn/vpn-project

# 1. Убеждаемся, что go.mod правильный
go mod tidy

# 2. Устанавливаем зависимости для мобильной сборки
go get golang.org/x/mobile/bind
go get golang.org/x/mobile/cmd/gomobile

# 3. Инициализируем gomobile
gomobile init

# 4. Собираем AAR
gomobile bind -target=android -androidapi=21 -o vpn-client.aar ./android

# 5. Проверяем размер и содержимое
ls -lh vpn-client.aar
unzip -l vpn-client.aar | head -20

# С подробным выводом
gomobile bind -v -target=android -androidapi=21 -o vpn-client.aar ./android

Важно

	AAR будет содержать только код, необходимый для работы VPN клиента
	Серверная часть (internal/server) не попадет в AAR
	cmd/ директории не попадут в AAR
	Размер AAR будет ~2-5 MB
*/

package vpn

import (
	"fmt"
	"os"
	"sync"

	"github.com/PolinaSvet/vpn/internal/client"
	"github.com/PolinaSvet/vpn/internal/crypto"
)

var (
	vpnClient *client.Client
	clientMu  sync.Mutex
	logBuffer = NewLogBuffer(500)
	socketFD  int // сохраняем FD сокета
)

// StartVPN запускает VPN клиент и возвращает FD сокета для защиты
func StartVPN(tunFd int, serverAddr string, password string) int {
	clientMu.Lock()
	defer clientMu.Unlock()

	if vpnClient != nil {
		logBuffer.Add("INFO", "VPN already running")
		return -1
	}

	logBuffer.Add("INFO", fmt.Sprintf("Starting VPN, server: %s", serverAddr))

	tunFile := os.NewFile(uintptr(tunFd), "tun")
	if tunFile == nil {
		logBuffer.Add("ERROR", fmt.Sprintf("failed to create TUN file from fd %d", tunFd))
		return -1
	}

	ringLogger := &ringBufferLogger{buffer: logBuffer}

	cfg := &client.Config{
		ServerAddr:      serverAddr,
		TunName:         "tun0",
		TunIP:           "10.99.99.2",
		TunNetmask:      "255.255.255.0",
		MTU:             1400,
		RouteAllTraffic: false,
		CipherType:      crypto.AES256GCM,
		Password:        password,
		Log:             ringLogger,
		StatsInterval:   30,
	}

	var err error
	vpnClient, err = client.NewClientWithTun(cfg, tunFile)
	if err != nil {
		logBuffer.Add("ERROR", fmt.Sprintf("Failed to create client: %v", err))
		return -1
	}

	if err := vpnClient.Connect(); err != nil {
		vpnClient.Close()
		vpnClient = nil
		logBuffer.Add("ERROR", fmt.Sprintf("Failed to connect: %v", err))
		return -1
	}

	// Получаем FD сокета для защиты
	socketFD = vpnClient.GetUDPConnFD()
	logBuffer.Add("INFO", fmt.Sprintf("VPN started, socket FD: %d", socketFD))

	return socketFD
}

// GetUDPConnFD возвращает file descriptor UDP сокета
func GetUDPConnFD() int {
	return socketFD
}

// StopVPN останавливает VPN клиент
func StopVPN() string {
	clientMu.Lock()
	defer clientMu.Unlock()

	if vpnClient == nil {
		return "VPN not running"
	}

	logBuffer.Add("INFO", "Stopping VPN...")
	err := vpnClient.Close()
	vpnClient = nil
	socketFD = -1
	logBuffer.Add("INFO", "VPN stopped")

	if err != nil {
		return err.Error()
	}
	return "OK"
}

// IsRunning возвращает статус VPN
func IsRunning() bool {
	clientMu.Lock()
	defer clientMu.Unlock()
	return vpnClient != nil
}

// GetLogs возвращает все логи
func GetLogs() string {
	return formatLogEntries(logBuffer.GetAll())
}

// GetLogsLast возвращает последние N логов
func GetLogsLast(n int) string {
	return formatLogEntries(logBuffer.GetLast(n))
}

// SearchLogs ищет логи по тексту
func SearchLogs(filter string) string {
	return formatLogEntries(logBuffer.Search(filter))
}

// SearchLogsLimit ищет логи с ограничением по количеству
func SearchLogsLimit(filter string, limit int) string {
	return formatLogEntries(logBuffer.SearchLimit(filter, limit))
}

// ClearLogs очищает буфер логов
func ClearLogs() {
	logBuffer.Clear()
}

/*

Экспортированные функции (из Kotlin будут доступны все)
Функция	Описание
StartVPN(tunFd, serverAddr, password)	Запуск VPN
StopVPN()	Остановка VPN
IsRunning()	Статус VPN
GetLogs()	Все логи
GetLogsLast(n)	Последние N логов
SearchLogs(filter)	Поиск по тексту
SearchLogsLimit(filter, limit)	Поиск с ограничением
ClearLogs()	Очистить логи

*/
