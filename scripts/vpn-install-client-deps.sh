#!/bin/bash

echo "=== УСТАНОВКА ЗАВИСИМОСТЕЙ ДЛЯ VPN КЛИЕНТА ==="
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

# Функция проверки установки
is_installed() {
    command -v $1 >/dev/null 2>&1
}

# Меню выбора
echo -e "${BLUE}Что установить?${NC}"
echo "  1) Всё (Docker, curl, net-tools, iproute2)"
echo "  2) Только Docker (минимально для клиента)"
echo "  3) Только инструменты (curl, net-tools, iproute2)"
echo "  4) Выход"
echo ""
read -p "Выберите вариант [1-4]: " choice

case $choice in
    1|2|3)
        echo -e "${GREEN}Начинаем установку...${NC}"
        echo ""
        ;;
    4)
        echo "Выход"
        exit 0
        ;;
    *)
        echo -e "${RED}Неверный выбор${NC}"
        exit 1
        ;;
esac

# ============================================
# 1. ОБНОВЛЕНИЕ СИСТЕМЫ
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ] || [ "$choice" = "3" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}1. ОБНОВЛЕНИЕ СИСТЕМЫ${NC}"
    echo -e "${BLUE}========================================${NC}"
    sudo apt update && sudo apt upgrade -y
    echo -e "${GREEN}   ✅ Система обновлена${NC}"
    echo ""
fi

# ============================================
# 2. УСТАНОВКА ИНСТРУМЕНТОВ
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "3" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}2. УСТАНОВКА ИНСТРУМЕНТОВ${NC}"
    echo -e "${BLUE}========================================${NC}"
    sudo apt install -y curl wget net-tools iproute2 tcpdump dnsutils
    echo -e "${GREEN}   ✅ Инструменты установлены${NC}"
    echo ""
fi

# ============================================
# 3. УСТАНОВКА DOCKER
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}3. УСТАНОВКА DOCKER${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    if is_installed docker; then
        echo -e "${GREEN}   Docker уже установлен: $(docker --version)${NC}"
    else
        sudo apt install -y apt-transport-https ca-certificates curl software-properties-common
        curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg
        echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
        sudo apt update
        sudo apt install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
        sudo usermod -aG docker $USER
        echo -e "${GREEN}   ✅ Docker установлен: $(docker --version)${NC}"
    fi
    echo ""
fi

# ============================================
# 4. ВКЛЮЧЕНИЕ IP FORWARDING (для контейнера)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}4. ВКЛЮЧЕНИЕ IP FORWARDING${NC}"
    echo -e "${BLUE}========================================${NC}"
    sudo sysctl -w net.ipv4.ip_forward=1 > /dev/null
    echo "net.ipv4.ip_forward=1" | sudo tee -a /etc/sysctl.conf > /dev/null
    echo -e "${GREEN}   ✅ IP forwarding включен${NC}"
    echo ""
fi

# ============================================
# 5. ИТОГОВАЯ ИНФОРМАЦИЯ
# ============================================
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ УСТАНОВКА ЗАВЕРШЕНА!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}📊 ИНФОРМАЦИЯ:${NC}"
echo "   IP этой машины (клиент): $CLIENT_IP"
echo ""
echo -e "${YELLOW}🔧 Следующие шаги:${NC}"
echo "   1. Скопируйте проект на клиент:"
echo "      scp -r ~/GO_PROJECT/vpn/vpn-project user@$CLIENT_IP:~/"
echo ""
echo "   2. Запустите клиент:"
echo "      ./vpn-client-start.sh"
echo ""