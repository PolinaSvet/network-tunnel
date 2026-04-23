#!/bin/bash

echo "=== ЗАПУСК VPN КЛИЕНТА (TUN на хосте) ==="
echo ""

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Получаем IP клиентской машины
CLIENT_IP=$(hostname -I | awk '{print $1}')
echo -e "${YELLOW}IP этой машины (клиент): $CLIENT_IP${NC}"
echo ""

# Параметры сервера
SERVER_IP=${1:-"10.200.0.181"}
#SERVER_IP=${1:-"109.120.185.155"}
SERVER_PORT="8445"

echo -e "${YELLOW}Используется сервер: $SERVER_IP:$SERVER_PORT${NC}"
echo ""

# Проверка наличия Docker
if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker не установлен!${NC}"
    exit 1
fi

# Переход в директорию проекта
PROJECT_DIR="/home/polina/GO_PROJECT/vpn/vpn-project"
if [ ! -d "$PROJECT_DIR" ]; then
    echo -e "${RED}❌ Проект не найден в $PROJECT_DIR${NC}"
    exit 1
fi

cd $PROJECT_DIR
echo -e "${GREEN}   ✅ Проект найден: $PROJECT_DIR${NC}"
echo ""

# ============================================
# 1. ОСТАНОВКА СТАРЫХ КОНТЕЙНЕРОВ И ОЧИСТКА TUN
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}1. ОСТАНОВКА СТАРЫХ КОНТЕЙНЕРОВ${NC}"
echo -e "${BLUE}========================================${NC}"
docker stop vpn-client 2>/dev/null
docker rm vpn-client 2>/dev/null
sudo ip link delete tun0 2>/dev/null
echo -e "${GREEN}   ✅ Очистка выполнена${NC}"
echo ""

# ============================================
# 2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ${NC}"
echo -e "${BLUE}========================================${NC}"

sudo ip tuntap add mode tun tun0
sudo ip addr add 10.99.99.2/24 dev tun0
sudo ip link set tun0 up

echo -e "${GREEN}   ✅ TUN интерфейс создан: tun0 (10.99.99.2)${NC}"
echo ""

# ============================================
# 3. СОЗДАНИЕ КОНФИГА КЛИЕНТА
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}3. СОЗДАНИЕ КОНФИГА КЛИЕНТА${NC}"
echo -e "${BLUE}========================================${NC}"
mkdir -p configs
cat > configs/client-host.yaml << EOF
client:
  server_addr: "$SERVER_IP:$SERVER_PORT"
  tun_name: "tun0"
  tun_ip: "10.99.99.2"
  tun_netmask: "255.255.255.0"
  mtu: 1400
  route_all_traffic: false
  stats_interval: 30   

crypto:
  key_exchange: "x25519"
  cipher: "aes-256-gcm"
  password: "secure-vpn-password-2024"

logging:
  level: "debug" 
  format: "text"
  output: "stdout"

EOF
echo -e "${GREEN}   ✅ Конфиг создан (сервер: $SERVER_IP:$SERVER_PORT)${NC}"
echo ""

# ============================================
# 2. СБОРКА DOCKER ОБРАЗА
# ============================================

# Очистка старых контейнеров (только сервер)
echo -e "${YELLOW}🧹 Очистка старых контейнеров...${NC}"
docker stop vpn-client 2>/dev/null
docker rm vpn-client 2>/dev/null
echo -e "${GREEN}✅ Готово${NC}"
echo ""

docker build -f Dockerfile.client -t vpn-app . 
#docker build -t vpn-app . 
if [ $? -eq 0 ]; then
    echo -e "${GREEN}   ✅ Образ собран${NC}"
else
    echo -e "${RED}   ❌ Ошибка сборки образа${NC}"
    exit 1
fi
echo ""

# ============================================
# 4. ЗАПУСК КЛИЕНТА В DOCKER (с пробросом TUN)
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}4. ЗАПУСК VPN КЛИЕНТА${NC}"
echo -e "${BLUE}========================================${NC}"

docker run -d \
    --name vpn-client \
    --network host \
    --restart unless-stopped \
    --cap-add=NET_ADMIN \
    --cap-add=NET_RAW \
    --privileged \
    --device /dev/net/tun \
    -v /dev/net/tun:/dev/net/tun \
    -v $(pwd)/configs/client-host.yaml:/app/config.yaml \
    vpn-app \
      sh -c "go run cmd/vpn-client/main.go --config /app/config.yaml 2>&1"


sleep 5

if docker ps | grep -q vpn-client; then
    echo -e "${GREEN}   ✅ Клиент запущен${NC}"
else
    echo -e "${RED}   ❌ Ошибка запуска клиента${NC}"
    docker logs vpn-client --tail 20
    exit 1
fi
echo ""

sleep 2

# ============================================
# 5. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}5. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ${NC}"
echo -e "${BLUE}========================================${NC}"

MAIN_GATEWAY=$(ip route | grep default | head -1 | awk '{print $3}')
MAIN_IFACE=$(ip route | grep default | head -1 | awk '{print $5}')
echo -e "   Основной шлюз: $MAIN_GATEWAY ($MAIN_IFACE)"

# Сохраняем старый маршрут
OLD_DEFAULT=$(ip route show default | head -1)
echo "$OLD_DEFAULT" > /tmp/old-default-route-client.txt

# Добавляем маршрут к серверу напрямую
sudo ip route add $SERVER_IP via $MAIN_GATEWAY dev $MAIN_IFACE 2>/dev/null
echo -e "   ✅ Маршрут к серверу добавлен: $SERVER_IP -> $MAIN_GATEWAY"
echo ""

# 1. Включаем маршрут через VPN
sudo ip route del default
sudo ip route add default dev tun0


# ============================================
# 6. ПРОВЕРКА
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}6. ПРОВЕРКА${NC}"
echo -e "${BLUE}========================================${NC}"

echo -n "   TUN интерфейс на хосте: "
ip addr show tun0 2>/dev/null | grep -q "10.99.99.2" && echo -e "${GREEN}✅${NC}" || echo -e "${RED}❌${NC}"

sleep 2

echo -n "   Ping до сервера (10.99.99.1): "
ping -c 1 -W 3 10.99.99.1 > /dev/null 2>&1 && echo -e "${GREEN}✅${NC}" || echo -e "${RED}❌${NC}"
echo ""


# ============================================
# 9. ИНФОРМАЦИЯ ПО ДИАГНОСТИКЕ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}9. ДИАГНОСТИКА VPN${NC}"
echo -e "${BLUE}========================================${NC}"

echo -e "${YELLOW}📊 ТЕКУЩИЕ МАРШРУТЫ:${NC}"
ip route show | grep -E "default|$SERVER_IP|10.99.99" | sed 's/^/   /'
echo ""

echo -e "${YELLOW}🔍 ПРОВЕРКА ЧЕРЕЗ tcpdump:${NC}"
echo "   # Просмотр трафика на TUN интерфейсе:"
echo "   sudo tcpdump -i tun0 -n -v icmp"
echo ""
echo "   # Просмотр VPN трафика (UDP на сервер):"
echo "   sudo tcpdump -i enp0s3 -n udp port $SERVER_PORT"
echo ""
echo "   sudo tcpdump -i tun0 -n -v icmp"
echo ""

echo -e "${YELLOW}🔍 ПРОВЕРКА ЧЕРЕЗ Wireshark:${NC}"
echo "   # Запуск Wireshark:"
echo "   sudo wireshark &"
echo ""
echo "   # Фильтр для захвата VPN трафика:"
echo "   udp port $SERVER_PORT"
echo ""
echo "   # Фильтр для захвата реального трафика на сервере:"
echo "   host hub.docker.com or tls.handshake.extensions_server_name"
echo "   host hub.docker.com or host registry-1.docker.io or udp port 8445"
echo ""

echo -e "${YELLOW}🔍 ПРОВЕРКА ЧЕРЕЗ curl:${NC}"
echo "   # Проверка IP через VPN:"
echo "   curl ifconfig.me"
echo ""
echo "   # Проверка с явным указанием интерфейса:"
echo "   curl --interface tun0 ifconfig.me"
echo ""

# ============================================
# 10. ИТОГОВАЯ ИНФОРМАЦИЯ
# ============================================
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ VPN КЛИЕНТ ЗАПУЩЕН И АКТИВЕН!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}📊 ИНФОРМАЦИЯ:${NC}"
echo "   TUN интерфейс: tun0 (10.99.99.2)"
echo "   Сервер: $SERVER_IP:$SERVER_PORT"
echo "   Ваш IP через VPN: ${VPN_IP:-не определен}"
echo ""
echo -e "${YELLOW}🔧 ОТКЛЮЧЕНИЕ VPN (вернуться к обычному интернету):${NC}"
echo "   sudo ip route del default"
echo "   sudo ip route add $OLD_DEFAULT"
echo ""
echo -e "${YELLOW}🔧 ВАЖНО!!! ВКЛЮЧЕНИЕ VPN на клиенте:${NC}"
echo "   sudo ip route show"
echo "   Вывод:"
echo "   default dev tun0 scope link"
echo "   10.0.0.0/8 dev enp0s3 proto kernel scope link src 10.200.1.115 metric 100"
echo "   10.99.99.0/24 dev tun0 proto kernel scope link src 10.99.99.2" 
echo "   10.200.0.181 via 10.0.0.1 dev enp0s3" 
echo "   sudo ip route show"
echo ""
echo "   Если нет, добавляем"
echo "   sudo ip route del default"
echo "   sudo ip route add default dev tun0"
echo "   sudo ip route add 10.200.0.181 via 10.0.0.1 dev enp0s3"
echo ""
echo -e "${YELLOW}📝 ЛОГИ:${NC}"
echo "   docker logs -f vpn-client"
echo ""

