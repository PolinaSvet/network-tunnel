// vpn/vpn-project/cmd/vpn-server/main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/PolinaSvet/vpn/internal/config"
	"github.com/PolinaSvet/vpn/internal/crypto"
	"github.com/PolinaSvet/vpn/internal/server"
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
		fmt.Printf("VPN Server version %s\n", appVersion)
		os.Exit(0)
	}

	cfg, err := config.Load(*configFile)
	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.NewLogger(&cfg.Logging)
	if err != nil {
		fmt.Printf("Ошибка инициализации логгера: %v\n", err)
		os.Exit(1)
	}

	log.Infof("VPN Server v%s", appVersion)
	log.Infof("Сервер слушает: %s", cfg.Server.Listen)
	log.Infof("Шифрование: %s", cfg.Crypto.Cipher)

	serverCfg := &server.Config{
		Listen:        cfg.Server.Listen,
		TunName:       cfg.Server.TunName,
		TunIP:         cfg.Server.TunIP,
		TunNetmask:    cfg.Server.TunNetmask,
		MTU:           cfg.Server.MTU,
		CipherType:    crypto.CipherType(cfg.Crypto.Cipher),
		Password:      cfg.Crypto.Password,
		Log:           log,
		AllowedCIDRs:  cfg.Server.AllowedCIDRs,
		IdleTimeout:   cfg.Server.IdleTimeout,
		StatsInterval: cfg.Server.StatsInterval,
	}

	srv, err := server.NewServer(serverCfg)
	if err != nil {
		log.Fatalf("Ошибка создания сервера: %v", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info("Получен сигнал завершения")
		srv.Stop()
	}()

	if err := srv.Run(); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}

	log.Info("Сервер остановлен")
}
