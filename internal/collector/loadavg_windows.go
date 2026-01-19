//go:build windows

package collector

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
)

// LoadAverageCollector собирает статистику средней загрузки системы (Windows)
// Windows не имеет прямого аналога load average, используем приблизительную оценку
type LoadAverageCollector struct{}

// NewLoadAverageCollector создает новый сборщик load average
func NewLoadAverageCollector() *LoadAverageCollector {
	return &LoadAverageCollector{}
}

// Name возвращает имя сборщика
func (c *LoadAverageCollector) Name() string {
	return collectorNameLoadAverage
}

// Collect собирает приблизительную статистику load average (Windows)
func (c *LoadAverageCollector) Collect(ctx context.Context) (interface{}, error) {
	// Использутся wmic для получения информации о процессоре
	cmd := exec.CommandContext(ctx, "wmic", "cpu", "get", "loadpercentage", "/value")
	output, err := cmd.Output()
	if err != nil {
		// Возвращаются нулевые значения, если не удалось получить
		return &LoadAverageStats{Load1: 0, Load5: 0, Load15: 0}, nil
	}

	// Парсинг вывода wmic
	lines := strings.Split(string(output), "\n")
	var loadPercent float64

	for _, line := range lines {
		if strings.HasPrefix(line, "LoadPercentage=") {
			value := strings.TrimPrefix(line, "LoadPercentage=")
			value = strings.TrimSpace(value)
			if percent, err := strconv.ParseFloat(value, 64); err == nil {
				loadPercent = percent / 100.0 // Конвертация в формат load average
				break
			}
		}
	}

	// Используется одно значение для всех (Windows не имеет исторических данных)
	stats := LoadAverageStats{
		Load1:  loadPercent,
		Load5:  loadPercent,
		Load15: loadPercent,
	}

	return &stats, nil
}
