SHELL := /bin/bash
.ONESHELL:
.SHELLFLAGS := -eu -o pipefail -c

.PHONY: help build clean test deps fmt lint

# Переменные
BINARY_SERVER=bin/vpn-server
BINARY_CLIENT=bin/vpn-client
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOLINT=golangci-lint

# Цвета для вывода
GREEN=\033[0;32m
RED=\033[0;31m
NC=\033[0m

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

deps: ## Установить зависимости
	@echo "$(GREEN)Установка зависимостей...$(NC)"
	$(GOMOD) download
	$(GOMOD) tidy

fmt: ## Форматировать код
	@echo "$(GREEN)Форматирование кода...$(NC)"
	$(GOFMT) ./...

lint: ## Запустить линтер
	@echo "$(GREEN)Запуск линтера...$(NC)"
	$(GOLINT) run ./...

build: fmt lint ## Собрать бинарные файлы
	@echo "$(GREEN)Сборка сервера...$(NC)"
	$(GOBUILD) -o $(BINARY_SERVER) -ldflags="-s -w" cmd/vpn-server/main.go
	@echo "$(GREEN)Сборка клиента...$(NC)"
	$(GOBUILD) -o $(BINARY_CLIENT) -ldflags="-s -w" cmd/vpn-client/main.go
	@echo "$(GREEN)Сборка завершена!$(NC)"

clean: ## Очистить бинарные файлы
	@echo "$(GREEN)Очистка...$(NC)"
	rm -f $(BINARY_SERVER) $(BINARY_CLIENT)
	rm -rf bin/*
	@echo "$(GREEN)Готово!$(NC)"

test: ## Запустить все тесты
	@echo "$(GREEN)Запуск тестов...$(NC)"
	$(GOTEST) -v -cover ./...

test-crypto: ## Запустить тесты шифрования
	@echo "$(GREEN)Запуск тестов шифрования...$(NC)"
	$(GOTEST) -v ./internal/crypto/...

bench-crypto: ## Запустить бенчмарки шифрования
	@echo "$(GREEN)Запуск бенчмарков шифрования...$(NC)"
	$(GOTEST) -bench=. ./internal/crypto/...

# ==============================================
# ЗАПУСК VPN (ОСНОВНЫЕ КОМАНДЫ)
# ==============================================

vpn-server: ## Запустить VPN сервер (продакшен)
	@echo "$(GREEN)Запуск VPN сервера...$(NC)"
	sudo $(GOCMD) run cmd/vpn-server/main.go --config configs/config-server-remote.yaml

vpn-client: ## Запустить VPN клиент (продакшен)
	@echo "$(GREEN)Запуск VPN клиента...$(NC)"
	sudo $(GOCMD) run cmd/vpn-client/main.go --config configs/config-client-remote.yaml

vpn-server-dev: ## Запустить VPN сервер (режим разработки)
	@echo "$(GREEN)Запуск VPN сервера (dev)...$(NC)"
	sudo $(GOCMD) run cmd/vpn-server/main.go --config configs/dev-server.yaml

vpn-client-dev: ## Запустить VPN клиент (режим разработки)
	@echo "$(GREEN)Запуск VPN клиента (dev)...$(NC)"
	sudo $(GOCMD) run cmd/vpn-client/main.go --config configs/dev-client.yaml

# ==============================================
# УПРАВЛЕНИЕ VPN (СКРИПТЫ)
# ==============================================

vpn-start: ## Запустить VPN с полной маршрутизацией (браузер)
	@echo "$(GREEN)Запуск VPN с полной маршрутизацией...$(NC)"
	./scripts/vpn-prg-client-start.sh

vpn-stop: ## Остановить VPN и восстановить маршруты
	@echo "$(GREEN)Остановка VPN...$(NC)"
	./scripts/vpn-prg-client-stop.sh

check-ip: ## Проверить текущий IP адрес
	@echo "$(GREEN)Проверка IP...$(NC)"
	@echo "Обычный IP:"
	curl -s ifconfig.me 2>/dev/null || echo "не определен"
	@echo ""
	@echo "IP через VPN (tun0):"
	curl -s --interface tun0 ifconfig.me 2>/dev/null || echo "VPN не активен"

# ==============================================
# ТЕСТОВЫЕ УТИЛИТЫ (для разработки)
# ==============================================

tun-test: ## Тест TUN устройства
	@echo "$(GREEN)Тест TUN устройства...$(NC)"
	sudo $(GOCMD) run cmd/tun-test/main.go

udp-test-server: ## Тест UDP сервера
	@echo "$(GREEN)Тест UDP сервера...$(NC)"
	go run cmd/udp-test/main.go -mode server -local :8888

udp-test-client: ## Тест UDP клиента
	@echo "$(GREEN)Тест UDP клиента...$(NC)"
	go run cmd/udp-test/main.go -mode client -remote 127.0.0.1:8888

simple-test-server: ## Тест TUN+UDP сервера (без шифрования)
	@echo "$(GREEN)Тест TUN+UDP сервера...$(NC)"
	sudo $(GOCMD) run cmd/simple-tun-udp-test/main.go -mode server \
		-tun-ip 10.99.99.1 -tun-name tun-test -udp 0.0.0.0:8889

simple-test-client: ## Тест TUN+UDP клиента (без шифрования)
	@echo "$(GREEN)Тест TUN+UDP клиента...$(NC)"
	sudo $(GOCMD) run cmd/simple-tun-udp-test/main.go -mode client \
		-tun-ip 10.99.99.2 -tun-name tun-test2 -peer 127.0.0.1:8889

encrypted-test-server: ## Тест зашифрованного UDP сервера
	@echo "$(GREEN)Тест зашифрованного UDP сервера...$(NC)"
	go run cmd/encrypted-test/main.go -mode server

encrypted-test-client: ## Тест зашифрованного UDP клиента
	@echo "$(GREEN)Тест зашифрованного UDP клиента...$(NC)"
	go run cmd/encrypted-test/main.go -mode client

test-http-server: ## Запуск HTTP echo сервера для тестирования
	@echo "$(GREEN)Запуск HTTP echo сервера...$(NC)"
	go run cmd/test-http-server/main.go

# ==============================================
# УТИЛИТЫ
# ==============================================

cleanup-tun: ## Очистить все TUN интерфейсы
	@echo "$(GREEN)Очистка TUN интерфейсов...$(NC)"
	sudo ip link delete tun0 2>/dev/null || true
	sudo ip link delete tun-test 2>/dev/null || true
	sudo ip link delete tun-test2 2>/dev/null || true
	@echo "$(GREEN)Готово$(NC)"

setup-nat: ## Настроить NAT на сервере
	@echo "$(GREEN)Настройка NAT...$(NC)"
	./scripts/setup-nat.sh

# ==============================================
# СБОРКА БИНАРНЫХ ФАЙЛОВ
# ==============================================

build-server: ## Собрать только сервер
	@echo -e "$(GREEN)Сборка сервера...$(NC)"
	mkdir -p bin
	$(GOBUILD) -o $(BINARY_SERVER) -ldflags="-s -w" cmd/vpn-server/main.go
	@echo -e "$(GREEN)✅ Сервер собран: $(BINARY_SERVER)$(NC)"

build-client: ## Собрать только клиент
	@echo -e "$(GREEN)Сборка клиента...$(NC)"
	mkdir -p bin
	$(GOBUILD) -o $(BINARY_CLIENT) -ldflags="-s -w" cmd/vpn-client/main.go
	@echo -e "$(GREEN)✅ Клиент собран: $(BINARY_CLIENT)$(NC)"

build-all: build-server build-client ## Собрать сервер и клиент

# ==============================================
# ЗАПУСК ИЗ БИНАРНЫХ ФАЙЛОВ
# ==============================================

run-server-bin: build-server ## Запустить сервер из собранного бинарника
	@echo -e "$(GREEN)Запуск сервера из $(BINARY_SERVER)...$(NC)"
	sudo $(BINARY_SERVER) --config configs/config-server-remote.yaml

run-client-bin: build-client ## Запустить клиент из собранного бинарника
	@echo -e "$(GREEN)Запуск клиента из $(BINARY_CLIENT)...$(NC)"
	sudo $(BINARY_CLIENT) --config configs/config-client-remote.yaml


# ==============================================
# ANDROID (GOMOBILE)
# ==============================================

.PHONY: android-clean android-deps android-build android-build-verbose android-info android-build-quick

# Переменные для Android
AAR_OUTPUT=bin/vpn-client.aar
ANDROID_API=21

android-deps: ## Установить зависимости для Android сборки
	@echo -e "$(GREEN)Установка зависимостей для Android...$(NC)"
	go get golang.org/x/mobile/bind
	go get golang.org/x/mobile/cmd/gomobile
	gomobile init
	@echo -e "$(GREEN)✅ Готово$(NC)"

android-clean: ## Очистить Android артефакты
	@echo -e "$(GREEN)Очистка Android артефактов...$(NC)"
	rm -f $(AAR_OUTPUT)
	rm -rf /tmp/gomobile-work-*
	@echo -e "$(GREEN)✅ Готово$(NC)"

android-build: android-deps ## Собрать AAR библиотеку для Android
	@echo -e "$(GREEN)Сборка AAR для Android...$(NC)"
	mkdir -p bin
	gomobile bind -target=android -androidapi=$(ANDROID_API) -o $(AAR_OUTPUT) ./android
	@echo -e "$(GREEN)✅ AAR собран: $(AAR_OUTPUT)$(NC)"
	@ls -lh $(AAR_OUTPUT)

android-build-verbose: android-deps ## Собрать AAR с подробным выводом
	@echo -e "$(GREEN)Сборка AAR для Android (verbose)...$(NC)"
	mkdir -p bin
	gomobile bind -v -target=android -androidapi=$(ANDROID_API) -o $(AAR_OUTPUT) ./android
	@echo -e "$(GREEN)✅ AAR собран: $(AAR_OUTPUT)$(NC)"

android-build-quick: ## Быстрая сборка AAR (без обновления зависимостей)
	@echo -e "$(GREEN)Быстрая сборка AAR для Android...$(NC)"
	mkdir -p bin
	gomobile bind -target=android -androidapi=$(ANDROID_API) -o $(AAR_OUTPUT) ./android
	@echo -e "$(GREEN)✅ AAR собран: $(AAR_OUTPUT)$(NC)"

android-info: ## Показать информацию о AAR
	@echo -e "$(GREEN)Информация о AAR:$(NC)"
	@if [ -f $(AAR_OUTPUT) ]; then \
		echo "  Файл: $(AAR_OUTPUT)"; \
		ls -lh $(AAR_OUTPUT); \
		echo ""; \
		echo "  Содержимое:"; \
		unzip -l $(AAR_OUTPUT) | head -20; \
	else \
		echo "  AAR не найден. Запустите: make android-build"; \
	fi