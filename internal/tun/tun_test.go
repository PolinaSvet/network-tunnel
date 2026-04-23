package tun

import (
	"net"
	"testing"
	"time"

	"github.com/PolinaSvet/vpn/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTUN(t *testing.T) {
	// Пропускаем тест если не Linux
	if testing.Short() {
		t.Skip("Skipping TUN test in short mode")
	}

	log := logger.DefaultLogger()

	cfg := &Config{
		Name:    "tun-test",
		MTU:     1500,
		Persist: false,
	}

	tun, err := NewTUN(cfg, log)
	if err != nil {
		t.Skipf("TUN не доступен: %v", err)
	}
	defer tun.Close()

	assert.NotNil(t, tun)
	assert.Equal(t, "tun-test", tun.Name())
	assert.Equal(t, 1500, tun.MTU())
	assert.True(t, tun.IsOpen())
}

func TestTUNSetIP(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping TUN test in short mode")
	}

	log := logger.DefaultLogger()

	cfg := &Config{
		Name: "tun-test",
		MTU:  1500,
	}

	tun, err := NewTUN(cfg, log)
	if err != nil {
		t.Skipf("TUN не доступен: %v", err)
	}
	defer tun.Close()

	ip := net.ParseIP("10.0.0.1")
	netmask := net.CIDRMask(24, 32)

	err = tun.SetIP(ip, netmask)
	require.NoError(t, err)

	assert.Equal(t, ip.String(), tun.IP().String())
}

func TestTUNReadWrite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping TUN test in short mode")
	}

	log := logger.DefaultLogger()

	cfg := &Config{
		Name: "tun-test",
		MTU:  1500,
	}

	tun, err := NewTUN(cfg, log)
	if err != nil {
		t.Skipf("TUN не доступен: %v", err)
	}
	defer tun.Close()

	ip := net.ParseIP("10.0.0.1")
	netmask := net.CIDRMask(24, 32)
	err = tun.SetIP(ip, netmask)
	require.NoError(t, err)

	// Тестовый IP пакет (ICMP echo request)
	testPacket := []byte{
		0x45, 0x00, 0x00, 0x54, // IP header
		0x00, 0x00, 0x40, 0x00,
		0x40, 0x01, 0x00, 0x00,
		0x0a, 0x00, 0x00, 0x01, // src 10.0.0.1
		0x0a, 0x00, 0x00, 0x02, // dst 10.0.0.2
		0x08, 0x00, 0x00, 0x00, // ICMP header
		0x00, 0x00, 0x00, 0x00,
	}

	// Записываем пакет
	n, err := tun.Write(testPacket)
	require.NoError(t, err)
	assert.Equal(t, len(testPacket), n)

	// Читаем пакет с таймаутом
	buf := make([]byte, 1500)

	// Используем горутину для чтения с таймаутом
	done := make(chan bool)
	go func() {
		_, _ = tun.Read(buf)
		done <- true
	}()

	select {
	case <-done:
		// Пакет прочитан
	case <-time.After(2 * time.Second):
		t.Log("Пакет не был прочитан (это нормально, если нет реального трафика)")
	}
}
