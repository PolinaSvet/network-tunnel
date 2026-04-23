#!/bin/bash

echo "=== ОСТАНОВКА VPN СЕРВЕРА ==="
echo ""

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Проверка наличия контейнера
if ! docker ps -a | grep -q vpn-server; then
    echo -e "${YELLOW}⚠️ Контейнер vpn-server не найден${NC}"
    exit 0
fi

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}1. ОСТАНОВКА КОНТЕЙНЕРА${NC}"
echo -e "${BLUE}========================================${NC}"
docker stop vpn-server
echo -e "${GREEN}   ✅ Контейнер остановлен${NC}"
echo ""

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}2. УДАЛЕНИЕ КОНТЕЙНЕРА${NC}"
echo -e "${BLUE}========================================${NC}"
docker rm vpn-server
echo -e "${GREEN}   ✅ Контейнер удален${NC}"
echo ""

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✅ VPN СЕРВЕР ОСТАНОВЛЕН!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}🔧 Для запуска сервера:${NC}"
echo "   ./vpn-prg-server-start.sh"
echo ""
