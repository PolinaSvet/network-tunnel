FROM golang:1.25

# Устанавливаем необходимые пакеты
RUN apt-get update && apt-get install -y \
    iproute2 \
    iputils-ping \
    net-tools \
    curl \
    tcpdump \
    iptables \
    dnsutils \
    && rm -rf /var/lib/apt/lists/*

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложения
RUN go build -o /vpn-server cmd/vpn-server/main.go
RUN go build -o /vpn-client cmd/vpn-client/main.go

# Команда по умолчанию
CMD ["/bin/bash"]