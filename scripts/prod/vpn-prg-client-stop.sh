#!/bin/bash

echo "=== ОСТАНОВКА VPN КЛИЕНТА И ВОССТАНОВЛЕНИЕ СИСТЕМЫ ==="
echo ""

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Получаем IP сервера (если передан как параметр)
#SERVER_IP=${1:-"10.200.0.181"}
SERVER_IP=${1:-"109.120.185.155"}

# ============================================
# 1. ВОССТАНОВЛЕНИЕ МАРШРУТОВ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}1. ВОССТАНОВЛЕНИЕ МАРШРУТОВ${NC}"
echo -e "${BLUE}========================================${NC}"

# Удаляем маршрут к серверу
sudo ip route del $SERVER_IP 2>/dev/null
echo -e "   ✅ Маршрут к серверу удален"

# Удаляем маршрут через VPN
sudo ip route del default dev tun0 2>/dev/null
echo -e "   ✅ Маршрут через VPN удален"

# Восстанавливаем старый маршрут по умолчанию
if [ -f /tmp/old-default-route-client.txt ]; then
    OLD_DEFAULT=$(cat /tmp/old-default-route-client.txt)
    if [ -n "$OLD_DEFAULT" ]; then
        sudo ip route add $OLD_DEFAULT 2>/dev/null
        echo -e "   ✅ Маршрут восстановлен: $OLD_DEFAULT"
    fi
    rm -f /tmp/old-default-route-client.txt
else
    # Пробуем восстановить через шлюз по умолчанию
    MAIN_GATEWAY=$(ip route | grep default | grep -v tun0 | head -1 | awk '{print $3}')
    MAIN_IFACE=$(ip route | grep default | grep -v tun0 | head -1 | awk '{print $5}')
    if [ -n "$MAIN_GATEWAY" ]; then
        sudo ip route add default via $MAIN_GATEWAY dev $MAIN_IFACE 2>/dev/null
        echo -e "   ✅ Маршрут восстановлен: default via $MAIN_GATEWAY dev $MAIN_IFACE"
    fi
fi
echo ""

# ============================================
# 2. ВОССТАНОВЛЕНИЕ DNS
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}2. ВОССТАНОВЛЕНИЕ DNS${NC}"
echo -e "${BLUE}========================================${NC}"

if [ -f /tmp/resolv.conf.backup ]; then
    sudo cp /tmp/resolv.conf.backup /etc/resolv.conf
    echo -e "${GREEN}   ✅ DNS восстановлен из бэкапа${NC}"
    rm -f /tmp/resolv.conf.backup
else
    # Восстанавливаем стандартный DNS
    echo "nameserver 10.0.0.1" | sudo tee /etc/resolv.conf > /dev/null
    echo "nameserver 8.8.8.8" | sudo tee -a /etc/resolv.conf > /dev/null
    echo -e "${GREEN}   ✅ DNS восстановлен (стандартный)${NC}"
fi
echo ""

# ============================================
# 3. УДАЛЕНИЕ TUN ИНТЕРФЕЙСА
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}3. УДАЛЕНИЕ TUN ИНТЕРФЕЙСА${NC}"
echo -e "${BLUE}========================================${NC}"

sudo ip link delete tun0 2>/dev/null
echo -e "${GREEN}   ✅ TUN интерфейс удален${NC}"
echo ""

# ============================================
# 4. ОСТАНОВКА КОНТЕЙНЕРА
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}4. ОСТАНОВКА КОНТЕЙНЕРА${NC}"
echo -e "${BLUE}========================================${NC}"

if docker ps | grep -q vpn-client; then
    docker stop vpn-client 2>/dev/null
    echo -e "${GREEN}   ✅ Контейнер остановлен${NC}"
    
    docker rm vpn-client 2>/dev/null
    echo -e "${GREEN}   ✅ Контейнер удален${NC}"
else
    echo -e "${YELLOW}   ⚠️ Контейнер vpn-client не найден${NC}"
fi
echo ""

docker rm vpn-client
echo -e "${GREEN}   ✅ Контейнер удален${NC}"
echo ""

# ============================================
# 5. ПРОВЕРКА ВОССТАНОВЛЕНИЯ
# ============================================
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}5. ПРОВЕРКА ВОССТАНОВЛЕНИЯ${NC}"
echo -e "${BLUE}========================================${NC}"

echo -n "   TUN интерфейс: "
ip addr show tun0 2>/dev/null | grep -q "tun0" && echo -e "${RED}❌ (еще существует)${NC}" || echo -e "${GREEN}✅ (удален)${NC}"

echo -n "   Интернет (8.8.8.8): "
ping -c 1 -W 3 8.8.8.8 > /dev/null 2>&1 && echo -e "${GREEN}✅${NC}" || echo -e "${RED}❌${NC}"

echo -n "   DNS (google.com): "
nslookup google.com > /dev/null 2>&1 && echo -e "${GREEN}✅${NC}" || echo -e "${RED}❌${NC}"

echo -n "   Внешний IP: "
curl -s --connect-timeout 3 ifconfig.me 2>/dev/null || echo "не определен"
echo ""

# ============================================
# 6. ИТОГОВАЯ ИНФОРМАЦИЯ
# ============================================
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ VPN КЛИЕНТ ОСТАНОВЛЕН${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}📊 ТЕКУЩИЕ МАРШРУТЫ:${NC}"
ip route show | head -5 | sed 's/^/   /'
echo ""
echo -e "${YELLOW}🔧 Для повторного запуска:${NC}"
echo "   ./vpn-prg-client-start.sh $SERVER_IP"
echo ""