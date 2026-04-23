#!/bin/bash

echo "=== УСТАНОВКА ЗАВИСИМОСТЕЙ ДЛЯ VPN СЕРВЕРА ==="
echo ""

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Получаем IP серверной машины
SERVER_IP=$(hostname -I | awk '{print $1}')
echo -e "${YELLOW}IP этой машины: $SERVER_IP${NC}"
echo ""

# Функция проверки установки
is_installed() {
    command -v $1 >/dev/null 2>&1
}

# Меню выбора
echo -e "${BLUE}Что установить?${NC}"
echo "  1) Всё (Go, Docker, VS Code, SSH, зависимости)"
echo "  2) Только Go и Docker (минимально для сервера)"
echo "  3) Только SSH и firewall"
echo "  4) Только Go"
echo "  5) Только Docker"
echo "  6) Только VS Code"
echo "  7) Выход"
echo ""
read -p "Выберите вариант [1-7]: " choice

case $choice in
    1|2|3|4|5|6)
        echo -e "${GREEN}Начинаем установку...${NC}"
        echo ""
        ;;
    7)
        echo "Выход"
        exit 0
        ;;
    *)
        echo -e "${RED}Неверный выбор${NC}"
        exit 1
        ;;
esac

# ============================================
# 1. НАСТРОЙКА SSH (если выбран вариант 1,2,3)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "3" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}1. НАСТРОЙКА SSH${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    # 1.1 Установка SSH сервера
    echo -e "${GREEN}1.1 Установка SSH сервера...${NC}"
    sudo apt update
    sudo apt install -y openssh-server
    echo -e "${GREEN}   ✅ SSH сервер установлен${NC}"
    
    # 1.2 Проверка статуса SSH
    echo -e "${GREEN}1.2 Запуск SSH...${NC}"
    sudo systemctl enable ssh
    sudo systemctl start ssh
    echo -e "${GREEN}   ✅ SSH запущен${NC}"
    
    # 1.3 Настройка SSH для безопасности
    echo -e "${GREEN}1.3 Настройка SSH...${NC}"
    sudo cp /etc/ssh/sshd_config /etc/ssh/sshd_config.backup 2>/dev/null
    sudo sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin no/' /etc/ssh/sshd_config
    sudo sed -i 's/#PasswordAuthentication yes/PasswordAuthentication yes/' /etc/ssh/sshd_config
    sudo sed -i 's/#PubkeyAuthentication yes/PubkeyAuthentication yes/' /etc/ssh/sshd_config
    sudo systemctl restart ssh
    echo -e "${GREEN}   ✅ SSH настроен${NC}"
    
    # 1.4 Создание SSH ключей
    echo -e "${GREEN}1.4 Создание SSH ключей...${NC}"
    if [ ! -f ~/.ssh/id_rsa ]; then
        ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa -N ""
        echo -e "${GREEN}   ✅ SSH ключи созданы${NC}"
    else
        echo -e "${GREEN}   ✅ SSH ключи уже существуют${NC}"
    fi
    
    # 1.5 Показ публичного ключа
    echo -e "${GREEN}1.5 Публичный ключ (для подключения с клиента):${NC}"
    echo -e "${YELLOW}"
    cat ~/.ssh/id_rsa.pub
    echo -e "${NC}"
    echo ""
fi

# ============================================
# 2. ОБНОВЛЕНИЕ СИСТЕМЫ (для всех вариантов кроме 6)
# ============================================
if [ "$choice" != "6" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}2. ОБНОВЛЕНИЕ СИСТЕМЫ${NC}"
    echo -e "${BLUE}========================================${NC}"
    sudo apt update && sudo apt upgrade -y
    sudo apt install -y net-tools iptables curl wget git ufw build-essential
    echo -e "${GREEN}   ✅ Система обновлена${NC}"
    echo ""
fi

# ============================================
# 3. УСТАНОВКА GO 1.25 (если выбран вариант 1,2,4)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ] || [ "$choice" = "4" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}3. УСТАНОВКА GO 1.25${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    if is_installed go; then
        echo -e "${GREEN}   Go уже установлен: $(go version)${NC}"
    else
        cd /tmp
        wget -q https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
        sudo rm -rf /usr/local/go
        sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
        echo 'export GOPATH=$HOME/go' >> ~/.bashrc
        echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.bashrc
        export PATH=$PATH:/usr/local/go/bin
        echo -e "${GREEN}   ✅ Go установлен: $(go version)${NC}"
    fi
    echo ""
fi

# ============================================
# 4. УСТАНОВКА DOCKER (если выбран вариант 1,2,5)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ] || [ "$choice" = "5" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}4. УСТАНОВКА DOCKER${NC}"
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
# 5. УСТАНОВКА VS CODE (если выбран вариант 1,6)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "6" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}5. УСТАНОВКА VS CODE${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    if is_installed code; then
        echo -e "${GREEN}   VS Code уже установлен${NC}"
    else
        wget -qO- https://packages.microsoft.com/keys/microsoft.asc | gpg --dearmor > packages.microsoft.gpg
        sudo install -o root -g root -m 644 packages.microsoft.gpg /etc/apt/trusted.gpg.d/
        sudo sh -c 'echo "deb [arch=amd64,arm64,armhf signed-by=/etc/apt/trusted.gpg.d/packages.microsoft.gpg] https://packages.microsoft.com/repos/code stable main" > /etc/apt/sources.list.d/vscode.list'
        sudo apt update
        sudo apt install -y code
        echo -e "${GREEN}   ✅ VS Code установлен${NC}"
    fi
    echo ""
fi

# ============================================
# 6. НАСТРОЙКА FIREWALL (для вариантов 1,2,3)
# ============================================
if [ "$choice" = "1" ] || [ "$choice" = "2" ] || [ "$choice" = "3" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}6. НАСТРОЙКА FIREWALL${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    # Разрешаем SSH
    sudo ufw allow 22/tcp comment 'SSH' 2>/dev/null
    # Разрешаем VPN порт
    sudo ufw allow 8445/udp comment 'VPN' 2>/dev/null
    # Включаем firewall
    sudo ufw --force enable 2>/dev/null
    sudo ufw status
    echo -e "${GREEN}   ✅ Firewall настроен${NC}"
    echo ""
fi

# ============================================
# 7. ВКЛЮЧЕНИЕ IP FORWARDING
# ============================================
if [ "$choice" != "6" ]; then
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}7. ВКЛЮЧЕНИЕ IP FORWARDING${NC}"
    echo -e "${BLUE}========================================${NC}"
    sudo sysctl -w net.ipv4.ip_forward=1 > /dev/null
    echo "net.ipv4.ip_forward=1" | sudo tee -a /etc/sysctl.conf > /dev/null
    echo -e "${GREEN}   ✅ IP forwarding включен${NC}"
    echo ""
fi

# ============================================
# 8. ИТОГОВАЯ ИНФОРМАЦИЯ
# ============================================
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ УСТАНОВКА ЗАВЕРШЕНА!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}📊 ИНФОРМАЦИЯ:${NC}"
echo "   IP этой машины: $SERVER_IP"
echo ""
echo -e "${YELLOW}🔧 Следующие шаги:${NC}"
echo "   1. Скопируйте проект на сервер:"
echo "      scp -r ~/GO_PROJECT/vpn/vpn-project user@$SERVER_IP:~/"
echo ""
echo "   2. Запустите скрипт запуска сервера:"
echo "      ./vpn-prg-server-start.sh"
echo ""