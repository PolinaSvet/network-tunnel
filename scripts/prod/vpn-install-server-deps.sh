#!/bin/bash

echo "=== АВТОМАТИЧЕСКОЕ РАЗВЕРТЫВАНИЕ VPN СЕРВЕРА ==="
echo ""

# ============================================
# КОНСТАНТЫ ДЛЯ НАСТРОЙКИ
# ============================================

# Цвета для вывода
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# ============================================
# ДАННЫЕ ДЛЯ ПОДКЛЮЧЕНИЯ К СЕРВЕРУ
# ============================================

# IP адрес сервера (обязательно заполнить!)
SERVER_IP="XXX.XXX.XXX.XXX"     # <-- ВВЕДИТЕ IP СЕРВЕРА
SERVER_PASS="XXX"               # <-- ВВЕДИТЕ ПАРОЛЬ
SERVER_USER="root"     # Пользователь для подключения
SERVER_PORT="22"       # Порт SSH


# Параметры VPN
DEFAULT_VPN_PORT="8445"

# Пути на локальной машине
LOCAL_PROJECT_DIR="/home/polina/GO_PROJECT/vpn/vpn-project"
LOCAL_SCRIPTS_DIR="$LOCAL_PROJECT_DIR/scripts/prod"

# Пути на удаленном сервере
REMOTE_BASE_DIR="/home/vpn"
REMOTE_PROJECT_DIR="$REMOTE_BASE_DIR/vpn-project"
REMOTE_SCRIPTS_DIR="$REMOTE_PROJECT_DIR/scripts/prod"

# Имена скриптов на сервере
SERVER_START_SCRIPT="vpn-prg-server-start.sh"
SERVER_STOP_SCRIPT="vpn-prg-server-stop.sh"

# Docker параметры
#DOCKER_IMAGE_NAME="vpn-app"
DOCKER_CONTAINER_NAME="vpn-server"

# Имя конфиг файла
#CONFIG_FILE_NAME="config-server-remote.yaml"

# ============================================
# ПРОВЕРКА ОБЯЗАТЕЛЬНЫХ ПАРАМЕТРОВ
# ============================================

check_required_params() {
    local has_error=0
    
    if [ -z "$SERVER_IP" ]; then
        echo -e "${RED}❌ Ошибка: SERVER_IP не задан!${NC}"
        echo -e "${YELLOW}   Отредактируйте скрипт и укажите IP адрес сервера${NC}"
        has_error=1
    fi
    
    if [ -z "$SERVER_PASS" ]; then
        echo -e "${RED}❌ Ошибка: SERVER_PASS не задан!${NC}"
        echo -e "${YELLOW}   Отредактируйте скрипт и укажите пароль${NC}"
        has_error=1
    fi
    
    if [ $has_error -eq 1 ]; then
        exit 1
    fi
    
    echo -e "${GREEN}✅ Все параметры проверены${NC}"
    echo -e "   Сервер: ${SERVER_IP}"
    echo -e "   Пользователь: ${SERVER_USER}"
    echo -e "   Порт: ${SERVER_PORT}"
    echo ""
}

# ============================================
# ФУНКЦИИ
# ============================================

# Функция для выполнения команды через SSH с паролем
ssh_exec() {
    sshpass -p "$SERVER_PASS" ssh -o StrictHostKeyChecking=no -p $SERVER_PORT $SERVER_USER@$SERVER_IP "$1"
}

# Функция для копирования файлов через SCP с паролем
scp_copy() {
    sshpass -p "$SERVER_PASS" scp -o StrictHostKeyChecking=no -P $SERVER_PORT -r "$1" "$SERVER_USER@$SERVER_IP:$2"
}

# Проверка наличия sshpass
check_sshpass() {
    if ! command -v sshpass &> /dev/null; then
        echo -e "${YELLOW}Установка sshpass...${NC}"
        sudo apt update && sudo apt install -y sshpass
    fi
}

# Проверка подключения
check_connection() {
    echo -e "${BLUE}Проверка подключения к $SERVER_IP...${NC}"
    if ssh_exec "echo 'OK'" 2>/dev/null | grep -q "OK"; then
        echo -e "${GREEN}✅ Подключение успешно${NC}"
        return 0
    else
        echo -e "${RED}❌ Не удалось подключиться к серверу${NC}"
        return 1
    fi
}

# Показать информацию о сервере
show_server_info() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}ИНФОРМАЦИЯ О СЕРВЕРЕ${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo -e "IP: ${GREEN}$SERVER_IP${NC}"
    echo -e "Пользователь: ${GREEN}$SERVER_USER${NC}"
    echo -e "Порт: ${GREEN}$SERVER_PORT${NC}"
    echo -e "VPN порт: ${GREEN}$DEFAULT_VPN_PORT${NC}"
    echo ""
    echo -e "${YELLOW}Содержимое /home:${NC}"
    ssh_exec "ls -la /home/"
    echo ""
    echo -e "${YELLOW}Статус SSH:${NC}"
    ssh_exec "systemctl status ssh --no-pager | head -5"
    echo ""
}

# Установка Docker на сервере
install_docker() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}УСТАНОВКА DOCKER НА СЕРВЕРЕ${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    ssh_exec "
        # Обновление системы
        apt update && apt upgrade -y
        apt install -y net-tools iptables curl wget git ufw build-essential
        
        # Установка Docker
        if ! command -v docker &> /dev/null; then
            apt install -y apt-transport-https ca-certificates curl software-properties-common
            curl -fsSL https://download.docker.com/linux/ubuntu/gpg | gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg
            echo \"deb [arch=\$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu \$(lsb_release -cs) stable\" | tee /etc/apt/sources.list.d/docker.list > /dev/null
            apt update
            apt install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
            usermod -aG docker \$USER
        fi
        
        echo \"✅ Docker установлен: \$(docker --version)\"
    "
}

# Создание папки и копирование проекта
copy_project() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}КОПИРОВАНИЕ ПРОЕКТА НА СЕРВЕР${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    # Создаем папку vpn на сервере
    ssh_exec "mkdir -p $REMOTE_BASE_DIR"
    
    # Копируем проект
    echo -e "${YELLOW}Копирование файлов...${NC}"
    scp_copy "$LOCAL_PROJECT_DIR" "$REMOTE_BASE_DIR/"
    
    echo -e "${GREEN}✅ Проект скопирован в $REMOTE_PROJECT_DIR${NC}"
    
    # Показываем содержимое
    echo -e "${YELLOW}Содержимое $REMOTE_BASE_DIR:${NC}"
    ssh_exec "ls -la $REMOTE_BASE_DIR/"
}

# Запуск VPN сервера
start_server() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}ЗАПУСК VPN СЕРВЕРА${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    ssh_exec "
        cd $REMOTE_SCRIPTS_DIR
        chmod +x $SERVER_START_SCRIPT
        ./$SERVER_START_SCRIPT
    "
}

# Остановка VPN сервера
stop_server() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}ОСТАНОВКА VPN СЕРВЕРА${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    ssh_exec "
        cd $REMOTE_SCRIPTS_DIR
        chmod +x $SERVER_STOP_SCRIPT
        ./$SERVER_STOP_SCRIPT
    "
}

# Показать логи сервера
show_logs() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}ЛОГИ VPN СЕРВЕРА${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    ssh_exec "docker logs --tail 50 $DOCKER_CONTAINER_NAME 2>&1"
}

# Проверить статус сервера
check_status() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}СТАТУС VPN СЕРВЕРА${NC}"
    echo -e "${BLUE}========================================${NC}"
    
    ssh_exec "
        echo '=== Docker контейнеры ==='
        docker ps -a | grep $DOCKER_CONTAINER_NAME || echo 'VPN сервер не запущен'
        echo ''
        echo '=== Порты ==='
        netstat -tulpn 2>/dev/null | grep $DEFAULT_VPN_PORT || echo 'Порт $DEFAULT_VPN_PORT не слушается'
    "
}

# Базовые команды для работы с сервером
show_commands() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}ПОЛЕЗНЫЕ КОМАНДЫ${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo -e "${YELLOW}Подключение к серверу:${NC}"
    echo "  ssh -p $SERVER_PORT $SERVER_USER@$SERVER_IP"
    echo ""
    echo -e "${YELLOW}Копирование файлов на сервер:${NC}"
    echo "  scp -P $SERVER_PORT -r /path/to/file $SERVER_USER@$SERVER_IP:$REMOTE_BASE_DIR/"
    echo ""
    echo -e "${YELLOW}Просмотр логов Docker:${NC}"
    echo "  ssh -p $SERVER_PORT $SERVER_USER@$SERVER_IP 'docker logs -f $DOCKER_CONTAINER_NAME'"
    echo ""
    echo -e "${YELLOW}Проверка порта $DEFAULT_VPN_PORT:${NC}"
    echo "  ssh -p $SERVER_PORT $SERVER_USER@$SERVER_IP 'netstat -tulpn | grep $DEFAULT_VPN_PORT'"
    echo ""
    echo -e "${YELLOW}Перезапуск Docker контейнера:${NC}"
    echo "  ssh -p $SERVER_PORT $SERVER_USER@$SERVER_IP 'docker restart $DOCKER_CONTAINER_NAME'"
    echo ""
    echo -e "${YELLOW}Остановка Docker контейнера:${NC}"
    echo "  ssh -p $SERVER_PORT $SERVER_USER@$SERVER_IP 'docker stop $DOCKER_CONTAINER_NAME'"
    echo ""
}

# Главное меню
show_menu() {
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}VPN СЕРВЕР - МЕНЮ УПРАВЛЕНИЯ${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${GREEN}1${NC}) Установить зависимости и настроить проект"
    echo -e "${GREEN}2${NC}) Запустить VPN сервер"
    echo -e "${GREEN}3${NC}) Остановить VPN сервер"
    echo -e "${GREEN}4${NC}) Показать статус сервера"
    echo -e "${GREEN}5${NC}) Показать логи сервера"
    echo -e "${GREEN}6${NC}) Показать информацию о сервере"
    echo -e "${GREEN}7${NC}) Показать полезные команды"
    echo -e "${GREEN}8${NC}) Выход"
    echo ""
    read -p "Выберите действие [1-8]: " choice
}

# Основная логика
main() {
    # Проверка обязательных параметров
    check_required_params
    
    # Проверка sshpass
    check_sshpass
    
    # Проверка подключения
    if ! check_connection; then
        exit 1
    fi
    
    while true; do
        show_menu
        case $choice in
            1)
                echo -e "${GREEN}Установка зависимостей и настройка проекта...${NC}"
                install_docker
                copy_project
                echo -e "${GREEN}✅ Установка завершена!${NC}"
                ;;
            2)
                echo -e "${GREEN}Запуск VPN сервера...${NC}"
                start_server
                ;;
            3)
                echo -e "${GREEN}Остановка VPN сервера...${NC}"
                stop_server
                ;;
            4)
                check_status
                ;;
            5)
                show_logs
                ;;
            6)
                show_server_info
                ;;
            7)
                show_commands
                ;;
            8)
                echo -e "${GREEN}Выход...${NC}"
                exit 0
                ;;
            *)
                echo -e "${RED}Неверный выбор${NC}"
                ;;
        esac
    done
}

# Запуск
main