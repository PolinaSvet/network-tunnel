// vpn/vpn-project/cmd/vpn-client/main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/PolinaSvet/vpn/internal/client"
	"github.com/PolinaSvet/vpn/internal/config"
	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/pkg/logger"
)

var (
	configFile = flag.String("config", "", "Путь к файлу конфигурации")
	version    = flag.Bool("version", false, "Показать версию")
)

const appVersion = "0.3.0"

func main() {
	flag.Parse()

	if *version {
		fmt.Printf("VPN Client version %s\n", appVersion)
		os.Exit(0)
	}

	// Загружаем конфигурацию
	cfg, err := config.Load(*configFile)
	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %v\n", err)
		os.Exit(1)
	}

	// Создаем логгер
	log, err := logger.NewLogger(&cfg.Logging)
	if err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v\n", err)
		os.Exit(1)
	}

	log.Infof("VPN Client v%s", appVersion)
	log.Infof("Сервер: %s", cfg.Client.ServerAddr)
	log.Infof("Шифрование: %s", cfg.Crypto.Cipher)

	// Создаем клиент
	clientCfg := &client.Config{
		ServerAddr:      cfg.Client.ServerAddr,
		TunName:         cfg.Client.TunName,
		TunIP:           cfg.Client.TunIP,
		TunNetmask:      cfg.Client.TunNetmask,
		MTU:             cfg.Client.MTU,
		RouteAllTraffic: cfg.Client.RouteAllTraffic,
		DNSServers:      cfg.Client.DNSServers,
		ExcludedRoutes:  cfg.Client.ExcludedRoutes,
		CipherType:      crypto.CipherType(cfg.Crypto.Cipher),
		Password:        cfg.Crypto.Password,
		Log:             log,
		StatsInterval:   cfg.Client.StatsInterval,
	}

	cli, err := client.NewClient(clientCfg)
	if err != nil {
		log.Fatalf("Ошибка создания клиента: %v", err)
	}
	defer cli.Close()

	// Подключаемся к серверу
	if err := cli.Connect(); err != nil {
		log.Fatalf("Ошибка подключения: %v", err)
	}

	log.Info("✅ VPN клиент запущен и подключен к серверу")
	log.Infof("TUN интерфейс: %s, IP: %s", cfg.Client.TunName, cfg.Client.TunIP)
	log.Info("Нажмите Ctrl+C для выхода")

	// Обработка сигналов
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Info("Получен сигнал завершения, отключаемся...")

	log.Info("Клиент остановлен")
}
