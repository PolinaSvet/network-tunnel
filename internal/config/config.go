package config

import (
	"fmt"
	"strings"

	"github.com/PolinaSvet/vpn/pkg/logger"
	"github.com/spf13/viper"
)

// Config основная структура конфигурации
type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Client      ClientConfig      `mapstructure:"client"`
	Crypto      CryptoConfig      `mapstructure:"crypto"`
	Logging     logger.Config     `mapstructure:"logging"`
	Obfuscation ObfuscationConfig `mapstructure:"obfuscation"` // новое поле
}

// ServerConfig конфигурация сервера
type ServerConfig struct {
	Listen        string   `mapstructure:"listen"`
	TunName       string   `mapstructure:"tun_name"`
	TunIP         string   `mapstructure:"tun_ip"`
	TunNetmask    string   `mapstructure:"tun_netmask"`
	MTU           int      `mapstructure:"mtu"`
	MaxClients    int      `mapstructure:"max_clients"`
	AllowedCIDRs  []string `mapstructure:"allowed_cidrs"`  // Список разрешенных IP/CIDR
	IdleTimeout   int      `mapstructure:"idle_timeout"`   // Таймаут бездействия клиента (секунды)
	StatsInterval int      `mapstructure:"stats_interval"` // Интервал вывода статистики (секунды)
}

// ClientConfig конфигурация клиента
type ClientConfig struct {
	ServerAddr      string   `mapstructure:"server_addr"`
	TunName         string   `mapstructure:"tun_name"`
	TunIP           string   `mapstructure:"tun_ip"`
	TunNetmask      string   `mapstructure:"tun_netmask"`
	MTU             int      `mapstructure:"mtu"`
	RouteAllTraffic bool     `mapstructure:"route_all_traffic"`
	DNSServers      []string `mapstructure:"dns_servers"`
	ExcludedRoutes  []string `mapstructure:"excluded_routes"`
	StatsInterval   int      `mapstructure:"stats_interval"` // Интервал вывода статистики (секунды)
}

// CryptoConfig конфигурация шифрования
type CryptoConfig struct {
	KeyExchange string `mapstructure:"key_exchange"` // x25519
	Cipher      string `mapstructure:"cipher"`       // aes-256-gcm, chacha20-poly1305
	KeyFile     string `mapstructure:"key_file"`
	Password    string `mapstructure:"password"` // пароль для аутентификации
}

// ObfuscationConfig конфигурация обфускации
type ObfuscationConfig struct {
	Enabled     bool    `mapstructure:"enabled"`
	Protocol    string  `mapstructure:"protocol"` // "quic", "dtls"
	PaddingMin  int     `mapstructure:"padding_min"`
	PaddingMax  int     `mapstructure:"padding_max"`
	PaddingProb float64 `mapstructure:"padding_probability"`
}

// Load загружает конфигурацию из файла
func Load(configFile string) (*Config, error) {
	v := viper.New()

	if configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
		v.AddConfigPath("/etc/vpn")
	}

	v.SetEnvPrefix("VPN")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("ошибка чтения конфигурации: %w", err)
		}
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("ошибка парсинга конфигурации: %w", err)
	}

	return &config, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.listen", ":8443")
	v.SetDefault("server.tun_name", "tun0")
	v.SetDefault("server.tun_ip", "10.99.99.1")
	v.SetDefault("server.tun_netmask", "255.255.255.0")
	v.SetDefault("server.mtu", 1500)
	v.SetDefault("server.max_clients", 100)
	v.SetDefault("server.allowed_cidrs", []string{})
	v.SetDefault("server.idle_timeout", 300)  // 5 минут
	v.SetDefault("server.stats_interval", 60) // 60 секунд

	v.SetDefault("client.server_addr", "localhost:8443")
	v.SetDefault("client.tun_name", "tun0")
	v.SetDefault("client.tun_ip", "10.99.99.2")
	v.SetDefault("client.tun_netmask", "255.255.255.0")
	v.SetDefault("client.mtu", 1500)
	v.SetDefault("client.route_all_traffic", false)
	v.SetDefault("client.dns_servers", []string{})
	v.SetDefault("client.excluded_routes", []string{})
	v.SetDefault("client.stats_interval", 60) // 60 секунд

	v.SetDefault("crypto.key_exchange", "x25519")
	v.SetDefault("crypto.cipher", "aes-256-gcm")
	v.SetDefault("crypto.password", "")

	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "text")
	v.SetDefault("logging.output", "stdout")

}
