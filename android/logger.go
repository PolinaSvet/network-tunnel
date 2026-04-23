// android/logger.go
package vpn

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/PolinaSvet/vpn/pkg/logger"
)

// LogEntry структура записи лога
type LogEntry struct {
	Timestamp int64
	Level     string
	Message   string
}

// LogBuffer кольцевой буфер для логов
type LogBuffer struct {
	entries []LogEntry
	size    int
	index   int
	count   int
	mu      sync.RWMutex
}

// NewLogBuffer создает новый кольцевой буфер
func NewLogBuffer(size int) *LogBuffer {
	return &LogBuffer{
		entries: make([]LogEntry, size),
		size:    size,
	}
}

// Add добавляет запись в буфер
func (b *LogBuffer) Add(level, message string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.entries[b.index] = LogEntry{
		Timestamp: time.Now().Unix(),
		Level:     level,
		Message:   message,
	}
	b.index = (b.index + 1) % b.size
	if b.count < b.size {
		b.count++
	}
}

// GetAll возвращает все записи
func (b *LogBuffer) GetAll() []LogEntry {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make([]LogEntry, b.count)
	for i := 0; i < b.count; i++ {
		idx := (b.index - b.count + i + b.size) % b.size
		result[i] = b.entries[idx]
	}
	return result
}

// Search возвращает записи, содержащие текст
func (b *LogBuffer) Search(filter string) []LogEntry {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if filter == "" {
		return b.GetAll()
	}

	filterLower := strings.ToLower(filter)
	result := make([]LogEntry, 0)

	for i := 0; i < b.count; i++ {
		idx := (b.index - b.count + i + b.size) % b.size
		entry := b.entries[idx]
		if strings.Contains(strings.ToLower(entry.Level), filterLower) ||
			strings.Contains(strings.ToLower(entry.Message), filterLower) {
			result = append(result, entry)
		}
	}
	return result
}

// GetLast возвращает последние N записей
func (b *LogBuffer) GetLast(n int) []LogEntry {
	if n <= 0 {
		n = 500
	}
	all := b.GetAll()
	if len(all) > n {
		return all[len(all)-n:]
	}
	return all
}

// SearchLimit возвращает последние N записей, содержащих текст
func (b *LogBuffer) SearchLimit(filter string, limit int) []LogEntry {
	if limit <= 0 {
		limit = 500
	}
	all := b.Search(filter)
	if len(all) > limit {
		return all[len(all)-limit:]
	}
	return all
}

// Clear очищает буфер
func (b *LogBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.index = 0
	b.count = 0
	b.entries = make([]LogEntry, b.size)
}

// formatLogEntries форматирует записи логов в строку
func formatLogEntries(entries []LogEntry) string {
	if len(entries) == 0 {
		return ""
	}

	var builder strings.Builder
	for _, e := range entries {
		t := time.Unix(e.Timestamp, 0).Format("2006-01-02 15:04:05")
		builder.WriteString(fmt.Sprintf("[%s] %s: %s\n", t, e.Level, e.Message))
	}
	return builder.String()
}

// ringBufferLogger адаптер логгера для кольцевого буфера
type ringBufferLogger struct {
	buffer *LogBuffer
}

func (l *ringBufferLogger) Debug(args ...interface{}) {
	l.buffer.Add("DEBUG", fmt.Sprint(args...))
}

func (l *ringBufferLogger) Info(args ...interface{}) {
	l.buffer.Add("INFO", fmt.Sprint(args...))
}

func (l *ringBufferLogger) Warn(args ...interface{}) {
	l.buffer.Add("WARN", fmt.Sprint(args...))
}

func (l *ringBufferLogger) Error(args ...interface{}) {
	l.buffer.Add("ERROR", fmt.Sprint(args...))
}

func (l *ringBufferLogger) Fatal(args ...interface{}) {
	l.buffer.Add("FATAL", fmt.Sprint(args...))
}

func (l *ringBufferLogger) Debugf(format string, args ...interface{}) {
	l.buffer.Add("DEBUG", fmt.Sprintf(format, args...))
}

func (l *ringBufferLogger) Infof(format string, args ...interface{}) {
	l.buffer.Add("INFO", fmt.Sprintf(format, args...))
}

func (l *ringBufferLogger) Warnf(format string, args ...interface{}) {
	l.buffer.Add("WARN", fmt.Sprintf(format, args...))
}

func (l *ringBufferLogger) Errorf(format string, args ...interface{}) {
	l.buffer.Add("ERROR", fmt.Sprintf(format, args...))
}

func (l *ringBufferLogger) Fatalf(format string, args ...interface{}) {
	l.buffer.Add("FATAL", fmt.Sprintf(format, args...))
}

func (l *ringBufferLogger) WithField(key string, value interface{}) logger.Logger {
	return l
}

func (l *ringBufferLogger) WithFields(fields map[string]interface{}) logger.Logger {
	return l
}
