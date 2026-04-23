package logger

import (
	"bytes"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "default config",
			cfg: &Config{
				Level:  "info",
				Format: "text",
				Output: "stdout",
			},
			wantErr: false,
		},
		{
			name: "json format",
			cfg: &Config{
				Level:  "debug",
				Format: "json",
				Output: "stdout",
			},
			wantErr: false,
		},
		{
			name: "invalid level",
			cfg: &Config{
				Level:  "invalid",
				Format: "text",
				Output: "stdout",
			},
			wantErr: false, // должен использовать уровень по умолчанию
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := NewLogger(tt.cfg)
			assert.NoError(t, err)
			assert.NotNil(t, logger)
		})
	}
}

func TestLogrusLogger_Methods(t *testing.T) {
	// Перенаправляем вывод логгера для тестирования
	var buf bytes.Buffer
	log := logrus.New()
	log.SetOutput(&buf)
	log.SetLevel(logrus.DebugLevel)

	logger := &LogrusLogger{
		entry: logrus.NewEntry(log),
	}

	// Тестируем базовые методы
	t.Run("basic methods", func(t *testing.T) {
		logger.Debug("debug message")
		logger.Info("info message")
		logger.Warn("warn message")
		logger.Error("error message")

		assert.Contains(t, buf.String(), "debug message")
		assert.Contains(t, buf.String(), "info message")
		assert.Contains(t, buf.String(), "warn message")
		assert.Contains(t, buf.String(), "error message")
	})

	// Очищаем буфер
	buf.Reset()

	// Тестируем форматированные методы
	t.Run("formatted methods", func(t *testing.T) {
		logger.Debugf("debug %s", "formatted")
		logger.Infof("info %s", "formatted")
		logger.Warnf("warn %s", "formatted")
		logger.Errorf("error %s", "formatted")

		output := buf.String()
		assert.Contains(t, output, "debug formatted")
		assert.Contains(t, output, "info formatted")
		assert.Contains(t, output, "warn formatted")
		assert.Contains(t, output, "error formatted")
	})

	buf.Reset()

	// Тестируем методы с полями
	t.Run("with fields", func(t *testing.T) {
		logger.WithField("key", "value").Info("message with field")
		assert.Contains(t, buf.String(), "key")
		assert.Contains(t, buf.String(), "value")
		assert.Contains(t, buf.String(), "message with field")

		buf.Reset()

		logger.WithFields(map[string]interface{}{
			"field1": "value1",
			"field2": "value2",
		}).Info("message with fields")

		output := buf.String()
		assert.Contains(t, output, "field1")
		assert.Contains(t, output, "value1")
		assert.Contains(t, output, "field2")
		assert.Contains(t, output, "value2")
		assert.Contains(t, output, "message with fields")
	})
}

func TestDefaultLogger(t *testing.T) {
	logger := DefaultLogger()
	assert.NotNil(t, logger)

	// Проверяем, что методы работают
	assert.NotPanics(t, func() {
		logger.Info("test")
		logger.Infof("test %s", "formatted")
	})
}
