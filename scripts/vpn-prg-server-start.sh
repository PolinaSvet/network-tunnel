#!/bin/bash

echo "=== ЗАПУСК VPN СЕРВЕРА (TUN на хосте) ==="
echo ""

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Получаем IP серверной машины
SERVER_IP=$(hostname -I | awk '{print $1}')
echo -e "${YELLOW}IP этой машины (сервер): $SERVER_IP${NC}"
echo ""

# IP клиентской машины
CLIENT_IP=${1:-"10.200.1.115"}
echo -e "${YELLOW}IP клиентской машины: $CLIENT_IP${NC}"
echo ""

# Проверка наличия Docker
if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker не установлен!${NC}"
    exit 1
fi

# Переход в директорию проекта
PROJECT_DIR="/home/xxx/vpn-project"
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
docker stop vpn-server 2>/dev/null
docker rm vpn-server 2>/dev/null
sudo ip link delete tun0 2>/dev/null
echo -e "${GREEN}   ✅ Очистка выполнена${NC}"
echo ""

# ============================================
# 2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}2. СОЗДАНИЕ TUN ИНТЕРФЕЙСА НА ХОСТЕ${NC}"
echo -e "${BLUE}========================================${NC}"

# Создаем TUN интерфейс
sudo ip tuntap add mode tun tun0
sudo ip addr add 10.99.99.1/24 dev tun0
sudo ip link set tun0 up

echo -e "${GREEN}   ✅ TUN интерфейс создан: tun0 (10.99.99.1)${NC}"
echo ""

# ============================================
# 3. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}3. НАСТРОЙКА МАРШРУТОВ НА ХОСТЕ${NC}"
echo -e "${BLUE}========================================${NC}"

MAIN_IFACE=$(ip route | grep default | head -1 | awk '{print $5}')
MAIN_GATEWAY=$(ip route | grep default | head -1 | awk '{print $3}')
echo -e "   Основной интерфейс: $MAIN_IFACE, шлюз: $MAIN_GATEWAY"

# Включаем IP forwarding
sudo sysctl -w net.ipv4.ip_forward=1 > /dev/null

# Настраиваем NAT
sudo iptables -t nat -A POSTROUTING -s 10.99.99.0/24 -o $MAIN_IFACE -j MASQUERADE 2>/dev/null
sudo iptables -A FORWARD -i tun0 -o $MAIN_IFACE -j ACCEPT 2>/dev/null
sudo iptables -A FORWARD -i $MAIN_IFACE -o tun0 -m state --state ESTABLISHED,RELATED -j ACCEPT 2>/dev/null

# Добавляем маршрут к клиенту
sudo ip route add 10.200.0.0/16 via 10.0.0.1 dev $MAIN_IFACE 2>/dev/null
#sudo ip route add 10.99.99.0/24 via $CLIENT_IP dev $MAIN_IFACE 2>/dev/null
echo -e "   ✅ Маршрут к клиенту добавлен: 10.99.99.0/24 -> $CLIENT_IP"
echo ""

# ============================================
# 4. СОЗДАНИЕ КОНФИГА СЕРВЕРА 
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}4. СОЗДАНИЕ КОНФИГА СЕРВЕРА${NC}"
echo -e "${BLUE}========================================${NC}"
mkdir -p configs
cat > configs/server-host.yaml << EOF
server:
  listen: "0.0.0.0:8445"
  tun_name: "tun0"
  tun_ip: "10.99.99.1"
  tun_netmask: "255.255.255.0"
  mtu: 1500
  max_clients: 10
  allowed_cidrs:
    - "0.0.0.0/0"    
  idle_timeout: 300       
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
echo -e "${GREEN}   ✅ Конфиг создан${NC}"
echo ""

# ============================================
# 5. ЗАПУСК СЕРВЕРА В DOCKER (с пробросом TUN)
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}5. ЗАПУСК VPN СЕРВЕРА${NC}"
echo -e "${BLUE}========================================${NC}"

# ============================================
# 2. СБОРКА DOCKER ОБРАЗА
# ============================================

# Очистка старых контейнеров (только сервер)
echo -e "${YELLOW}🧹 Очистка старых контейнеров...${NC}"
docker stop vpn-server 2>/dev/null
docker rm vpn-server 2>/dev/null
echo -e "${GREEN}✅ Готово${NC}"
echo ""

docker build -f Dockerfile.server -t vpn-app . 
#docker build -t vpn-app . 
if [ $? -eq 0 ]; then
    echo -e "${GREEN}   ✅ Образ собран${NC}"
else
    echo -e "${RED}   ❌ Ошибка сборки образа${NC}"
    exit 1
fi
echo ""

# Запускаем контейнер с пробросом TUN устройства
docker run -d \
    --name vpn-server \
    --network host \
    --restart unless-stopped \
    --cap-add=NET_ADMIN \
    --cap-add=NET_RAW \
    --privileged \
    --device /dev/net/tun \
    -v /dev/net/tun:/dev/net/tun \
    -v $(pwd)/configs/server-host.yaml:/app/config.yaml \
    vpn-app \
    sh -c "go run cmd/vpn-server/main.go --config /app/config.yaml 2>&1"


sleep 5

if docker ps | grep -q vpn-server; then
    echo -e "${GREEN}   ✅ Сервер запущен${NC}"
else
    echo -e "${RED}   ❌ Ошибка запуска сервера${NC}"
    docker logs vpn-server --tail 20
    exit 1
fi
echo ""

# ============================================
# 6. ПРОВЕРКА
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}6. ПРОВЕРКА${NC}"
echo -e "${BLUE}========================================${NC}"

echo -n "   TUN интерфейс на хосте: "
ip addr show tun0 2>/dev/null | grep -q "10.99.99.1" && echo -e "${GREEN}✅${NC}" || echo -e "${RED}❌${NC}"

# ============================================
# 7. ИТОГОВАЯ ИНФОРМАЦИЯ
# ============================================
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ VPN СЕРВЕР ЗАПУЩЕН!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}📊 ИНФОРМАЦИЯ:${NC}"
echo "   TUN интерфейс на хосте: tun0 (10.99.99.1)"
echo "   IP сервера: $SERVER_IP"
echo "   IP клиента: $CLIENT_IP"
echo ""
echo -e "${YELLOW}📝 ПРОСМОТР ЛОГОВ:${NC}"
echo "   docker logs -f vpn-server"
echo ""
echo -e "${YELLOW}🔧 ТЕСТИРОВАНИЕ:${NC}"
echo "   # На клиенте: ping 10.99.99.1"
echo "   # На сервере: ping 10.99.99.2"
echo ""
