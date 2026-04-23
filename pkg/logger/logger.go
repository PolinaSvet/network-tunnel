package logger

import (
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

// Config конфигурация логгера
type Config struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json или text
	Output string `mapstructure:"output"` // stdout, stderr или файл
	//StatsInterval int    `mapstructure:"stats_interval"` // 0 = отключено
}

// Logger интерфейс для логирования
type Logger interface {
	// Базовые методы
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})

	// Форматированные методы
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})

	// Методы с полями
	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
}

// LogrusLogger адаптер для logrus
type LogrusLogger struct {
	entry *logrus.Entry
}

// NewLogger создает новый логгер
func NewLogger(cfg *Config) (Logger, error) {
	log := logrus.New()

	// Устанавливаем уровень логирования
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// Устанавливаем формат
	switch cfg.Format {
	case "json":
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	default:
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	}

	// Устанавливаем вывод
	switch cfg.Output {
	case "stderr":
		log.SetOutput(os.Stderr)
	case "file":
		// TODO: реализовать запись в файл с ротацией
		log.SetOutput(os.Stdout)
	default:
		log.SetOutput(os.Stdout)
	}

	return &LogrusLogger{
		entry: logrus.NewEntry(log),
	}, nil
}

// Debug логирует debug сообщение
func (l *LogrusLogger) Debug(args ...interface{}) {
	l.entry.Debug(args...)
}

// Info логирует info сообщение
func (l *LogrusLogger) Info(args ...interface{}) {
	l.entry.Info(args...)
}

// Warn логирует warning сообщение
func (l *LogrusLogger) Warn(args ...interface{}) {
	l.entry.Warn(args...)
}

// Error логирует error сообщение
func (l *LogrusLogger) Error(args ...interface{}) {
	l.entry.Error(args...)
}

// Fatal логирует fatal сообщение и завершает программу
func (l *LogrusLogger) Fatal(args ...interface{}) {
	l.entry.Fatal(args...)
}

// Debugf логирует форматированное debug сообщение
func (l *LogrusLogger) Debugf(format string, args ...interface{}) {
	l.entry.Debugf(format, args...)
}

// Infof логирует форматированное info сообщение
func (l *LogrusLogger) Infof(format string, args ...interface{}) {
	l.entry.Infof(format, args...)
}

// Warnf логирует форматированное warning сообщение
func (l *LogrusLogger) Warnf(format string, args ...interface{}) {
	l.entry.Warnf(format, args...)
}

// Errorf логирует форматированное error сообщение
func (l *LogrusLogger) Errorf(format string, args ...interface{}) {
	l.entry.Errorf(format, args...)
}

// Fatalf логирует форматированное fatal сообщение и завершает программу
func (l *LogrusLogger) Fatalf(format string, args ...interface{}) {
	l.entry.Fatalf(format, args...)
}

// WithField добавляет поле в логгер
func (l *LogrusLogger) WithField(key string, value interface{}) Logger {
	return &LogrusLogger{
		entry: l.entry.WithField(key, value),
	}
}

// WithFields добавляет несколько полей в логгер
func (l *LogrusLogger) WithFields(fields map[string]interface{}) Logger {
	return &LogrusLogger{
		entry: l.entry.WithFields(fields),
	}
}

// DefaultLogger возвращает логгер по умолчанию
func DefaultLogger() Logger {
	cfg := &Config{
		Level:  "info",
		Format: "text",
		Output: "stdout",
	}
	logger, _ := NewLogger(cfg)
	return logger
}
