# Учебный проект: Сетевой туннель на Go

> **⚠️ ВАЖНОЕ ПРЕДУПРЕЖДЕНИЕ**
> 
> Данный проект создан **исключительно в образовательных целях** для изучения:
> - сетевых протоколов и принципов маршрутизации
> - технологий шифрования (AES-GCM, ChaCha20-Poly1305, X25519)
> - работы с TUN/TAP-интерфейсами
> - клиент-серверной архитектуры
> 
> Проект **не предназначен** для:
> - коммерческого использования
> - использования в противоправных целях
>
> Автор не несёт ответственности за любое использование данного программного обеспечения, нарушающее законодательство РФ или других стран.

## Описание проекта

Учебная реализация сетевого туннеля на Go с шифрованием трафика (AES-256-GCM / ChaCha20-Poly1305), поддержкой TUN-интерфейсов и аутентификацией по паролю. Проект создан для изучения низкоуровневых сетевых технологий и криптографии.

## Технические возможности

- **TUN-интерфейс** — создание виртуального сетевого интерфейса для маршрутизации пакетов
- **Шифрование** — AES-256-GCM или ChaCha20-Poly1305 с обменом ключами X25519
- **UDP-транспорт** — передача зашифрованных пакетов между клиентом и сервером
- **Аутентификация** — рукопожатие с обменом ключами и проверкой пароля
- **Маршрутизация** — перенаправление трафика через туннель (опционально)
- **Статистика** — счётчики пакетов и байт с настраиваемым интервалом
- **Idle timeout** — автоматическое отключение неактивных клиентов
- **White list** — ограничение доступа по IP/CIDR
- **Docker** — поддержка запуска в контейнерах
- **Логирование** — структурированное логирование с уровнями debug/info/warn/error

## Архитектура

```mermaid
flowchart TB
    subgraph Client["КЛИЕНТ (Linux)"]
        Browser["Браузер / curl<br>(10.99.99.2)"]
        TUN1["TUN (tun0)<br>10.99.99.2"]
        VPNClient["VPN Клиент<br>(шифрование)"]
        
        Browser --> TUN1 --> VPNClient
    end

    subgraph Server["СЕРВЕР (Linux / VPS)"]
        VPNServer["VPN Сервер (Docker или хост)<br>(10.99.99.1)"]
        TUN2["TUN (tun0)<br>10.99.99.1"]
        NAT["NAT + IP forwarding<br>(выход в интернет)"]
        
        VPNServer --> TUN2 --> NAT
    end

    Internet[("🌍 Интернет<br>8.8.8.8")]

    Client <-->|"UDP 8445"| Server
    Server <--> Internet
```

## Схема обмена пакетами (полный цикл)

```mermaid
sequenceDiagram
    participant Client as КЛИЕНТ (10.99.99.2)
    participant Server as СЕРВЕР (10.99.99.1)
    participant Internet as Интернет (8.8.8.8)

    Note over Client,Server: 1. РУКОПОЖАТИЕ (Установка соединения)

    Client->>Server: HandshakePacket (публичный ключ клиента)
    Note over Server: Генерация эфемерной пары<br>Вычисление общего секрета (X25519)<br>Генерация сессионного ключа (PBKDF2)
    Server-->>Client: HandshakePacket (публичный ключ сервера)
    Note over Client: Вычисление общего секрета (X25519)<br>Генерация сессионного ключа (PBKDF2)

    Note over Client,Server: 🔑 Сессионный ключ (AES-256-GCM / ChaCha20-Poly1305)

    Note over Client,Internet: 2. ИСХОДЯЩИЙ ПАКЕТ (КЛИЕНТ → СЕРВЕР → ИНТЕРНЕТ)

    Client->>Client: TUN интерфейс (10.99.99.2)<br>Исходный IP-пакет (ICMP Echo Request)
    Client->>Client: Кодирование в протокол туннеля<br>Version:1 | Type:0x01 | Length:N | Data
    Client->>Client: Шифрование (AES-256-GCM / ChaCha20-Poly1305)<br>Nonce(12) + Ciphertext + Auth Tag
    Client->>Client: Рандомизатор трафика (SimplePacket)<br>Magic(4) | Length(2) | Payload | Padding
    Client->>Server: UDP пакет на порт 8445

    Server->>Server: Дерандомизатор трафика (DecodeSimplePacket)<br>Извлечение Payload
    Server->>Server: Расшифровка (проверка тега)
    Server->>Server: Декодирование → получение IP-пакета
    Server->>Server: Запись в TUN (10.99.99.1)
    Server->>Server: Маршрутизация через NAT
    Server->>Internet: Отправка в интернет

    Note over Internet: → → → 8.8.8.8

    Note over Client,Internet: 3. ВХОДЯЩИЙ ПАКЕТ (ИНТЕРНЕТ → СЕРВЕР → КЛИЕНТ)

    Internet->>Server: Ответ от 8.8.8.8 (ICMP Echo Reply)

    Server->>Server: Запись в TUN (10.99.99.1)
    Server->>Server: Чтение из TUN → ответный IP-пакет
    Server->>Server: Кодирование + Шифрование + Рандомизатор
    Server->>Client: UDP пакет на порт 8445

    Client->>Client: Дерандомизатор + Расшифровка + Декодирование
    Client->>Client: Запись в TUN (10.99.99.2)
    Client->>Client: Передача в приложение (браузер, ping)

    Note over Client: ✅ Приложение получает ответ
```

## Особенности (безопасность, статистика, управление)

```mermaid
mindmap
  root((ОСОБЕННОСТИ))
    Безопасность
      X25519 для обмена ключами (защита от MITM)
      PBKDF2 для генерации сессионного ключа из пароля
      AES-256-GCM или ChaCha20-Poly1305
      Уникальный nonce для каждого пакета
    Рандомизатор трафика
      Случайное магическое число при каждом запуске
      Padding для маскировки размера пакетов (0-256 байт)
      Вероятность добавления padding: 70%
      Имитация реального трафика
    Статистика и мониторинг
      Счётчики пакетов и байт
      Idle timeout (автоотключение неактивных клиентов)
      White list (ограничение доступа по IP/CIDR)
      Периодический вывод статистики
    Управление сессиями
      Карта клиентов с синхронизацией (sync.RWMutex)
      Автообновление порта при переподключении
      Удаление старых сессий
```


## Структура проекта

```
vpn-project/
├── android/                 # gomobile + AndroidStudio
├── bin/                     # Бинарные файлы
├── cmd/                     # Точки входа
│   ├── vpn-client/          # VPN клиент
│   └── vpn-server/          # VPN сервер
├── internal/                # Внутренние пакеты
│   ├── client/              # Логика клиента
│   ├── config/              # Парсинг конфигурации
│   ├── crypto/              # Шифрование (AES-GCM, ChaCha20, handshake)
│   ├── obfuscation/         # Рандомизатор трафика
│   ├── server/              # Логика сервера
│   ├── tun/                 # TUN-устройство
│   └── tunnel/              # UDP транспорт и протокол
├── pkg/logger/              # Логирование
├── configs/                 # Конфигурационные файлы
├── scripts/                 # Скрипты для управления
├── Dockerfile               # Docker-образ
├── Dockerfile.client        # Docker-образ клиента
├── Dockerfile.server        # Docker-образ сервера
├── Makefile                 # Сборка и тесты
└── README.md                # Документация
```

## Требования

- Go 1.21+
- Linux (ядро с поддержкой TUN/TAP)
- Docker (опционально)
- Права root (для создания TUN-интерфейсов)

## Установка

### 1. Клонирование репозитория

```bash
git clone https://github.com/PolinaSvet/network-tunnel.git

```

### 2. Установка зависимостей

```bash
make deps
```

### 3. Сборка

```bash
# Сборка бинарных файлов
make build

# Или вручную
go build -o bin/vpn-server cmd/vpn-server/main.go
go build -o bin/vpn-client cmd/vpn-client/main.go
```

## Запуск и конфигурация

#### Для запуска сервера и клиента используются скрипты.

1. Для тестирования в локальной сети:
/vpn-project/scripts/
2. Для тестирования в разных сетях:
/vpn-project/scripts/prod/

## Запуск сервера

### 1) Скрипт для автоматического развертывания сервера
/vpn-project/scripts/prod/vpn-install-server-deps.sh

#### Функции:
1. УСТАНОВКА ЗАВИСИМОСТЕЙ И КОПИРОВАНИЕ ПРОЕКТА НА СЕРВЕР
2. УПРАВЛЕНИЕ VPN СЕРВЕРОМ

#### IP адрес сервера (обязательно заполнить!)
SERVER_IP="XXX.XXX.XXX.XXX"     # <-- ВВЕДИТЕ IP СЕРВЕРА<br>
SERVER_PASS="XXX"               # <-- ВВЕДИТЕ ПАРОЛЬ<br>
SERVER_USER="root"              # Пользователь для подключения<br>
SERVER_PORT="22"                # Порт SSH<br>

#### Пути на локальной машине
LOCAL_PROJECT_DIR="/home/XXX/GO_PROJECT/vpn/vpn-project"<br>
LOCAL_SCRIPTS_DIR="$LOCAL_PROJECT_DIR/scripts/prod"<br>

#### Пути на удаленном сервере
REMOTE_BASE_DIR="/home/vpn"<br>
REMOTE_PROJECT_DIR="$REMOTE_BASE_DIR/vpn-project"<br>
REMOTE_SCRIPTS_DIR="$REMOTE_PROJECT_DIR/scripts/prod"<br>

#### После запуска скрипта выбираем необходимые пункты меню:

#### VPN СЕРВЕР - МЕНЮ УПРАВЛЕНИЯ

1. Установить зависимости и настроить проект
2. Запустить VPN сервер
3. Остановить VPN сервер
4. Показать статус сервера
5. Показать логи сервера
6. Показать информацию о сервере
7. Показать полезные команды
8. Выход

####  2) Скрипт для запуска сервера
/vpn-project/scripts/prod/vpn-prg-server-start.sh

####  Функции:
1. ОСТАНОВКА СТАРЫХ КОНТЕЙНЕРОВ И ОЧИСТКА TUN
2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ
3. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ
4. СОЗДАНИЕ КОНФИГА СЕРВЕРА 
5. ЗАПУСК СЕРВЕРА В DOCKER (с пробросом TUN)
6. ПРОВЕРКА
7. ИТОГОВАЯ ИНФОРМАЦИЯ

####  3) Скрипт для останова сервера
/vpn-project/scripts/prod/vpn-prg-server-stop.sh

####  Функции:
1. ОСТАНОВКА КОНТЕЙНЕРА
2. УДАЛЕНИЕ КОНТЕЙНЕРА

## Запуск клиента

####  1) Скрипт для установки зависимостей на клиенте
/vpn-project/scripts/prod/vpn-install-client-deps.sh

Функции:
1. УСТАНОВКА ЗАВИСИМОСТЕЙ ДЛЯ VPN КЛИЕНТА

####  2) Скрипт для запуска клиента
/vpn-project/scripts/prod/vpn-prg-client-start.sh

####  Параметры (обязательно заполнить!)
SERVER_IP=${1:-"XXX.XXX.XXX.XXX"}<br>
SERVER_PORT="8445"<br>

####  Функции:
1. ОСТАНОВКА СТАРЫХ КОНТЕЙНЕРОВ И ОЧИСТКА TUN
2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ
3. СОЗДАНИЕ КОНФИГА КЛИЕНТА
4. ЗАПУСК КЛИЕНТА В DOCKER (с пробросом TUN)
5. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ
6. ПРОВЕРКА
7. ИНФОРМАЦИЯ ПО ДИАГНОСТИКЕ
8. ИТОГОВАЯ ИНФОРМАЦИЯ


####  3) Скрипт для останова клиента
/vpn-project/scripts/prod/vpn-prg-client-stop.sh

####  Функции:
1. ВОССТАНОВЛЕНИЕ МАРШРУТОВ
2. ВОССТАНОВЛЕНИЕ DNS
3. УДАЛЕНИЕ TUN ИНТЕРФЕЙСА
4. ОСТАНОВКА КОНТЕЙНЕРА
5. ПРОВЕРКА ВОССТАНОВЛЕНИЯ
6. ИТОГОВАЯ ИНФОРМАЦИЯ


### Запуск android клиента 

/vpn-project/android/android-studio/app-debug.apk


## Проверка работы

### 1. Проверка VPN-соединения

```bash
# Пинг до VPN-сервера
ping 10.99.99.1

# Должен получать ответы
```

### 2. Проверка IP через VPN

```bash
# Должен показать IP сервера
curl ifconfig.me

# Или с явным указанием интерфейса
curl --interface tun0 ifconfig.me
```

### 3. Просмотр логов

```bash
# Логи клиента
docker logs -f vpn-client

# Логи сервера
docker logs -f vpn-server
```

## Диагностика с помощью Wireshark

### Фильтры Wireshark

```bash
# 1. Запустить Wireshark с правами root
sudo wireshark

sudo curl -s https://hub.docker.com | head -20

# 2. Фильтр захвата (перед стартом)
host hub.docker.com

# 3. Фильтры отображения (после захвата)
tls.handshake.extensions_server_name == "hub.docker.com"

# Просмотр VPN трафика
udp.port == 8445

```

### Фильтры tcpdump

```bash
# Просмотр ICMP на TUN-интерфейсе (на клиенте)
sudo tcpdump -i tun0 -n icmp

# Просмотр UDP между клиентом и сервером
sudo tcpdump -i enp0s3 -n udp port 8445
```

## Отладка

### Проверка TUN-интерфейса

```bash
# На клиенте
ip addr show tun0
# Должен быть IP 10.99.99.2

# На сервере
ip addr show tun0
# Должен быть IP 10.99.99.1
```

### Проверка маршрутов

```bash
# На клиенте
ip route show default
# Должно быть: default dev tun0

# На сервере (обратный маршрут)
ip route show | grep 10.99.99
# Должно быть: 10.99.99.0/24 via 10.200.1.115 dev enp0s3 если в одной сети
```

### Проверка UDP-порта

```bash
# На сервере
sudo netstat -ulpn | grep 8445
# Должен быть процесс docker или go

# Проверка доступности
nc -vz 10.200.0.181 8445
```



## Лицензия

MIT License

Copyright (c) 2026 PolinaSvet

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Автор

PolinaSvet

Учебный проект для изучения сетевых технологий и криптографии





