//go:build linux

package collector

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// LoadAverageCollector собирает статистику средней загрузки системы (Linux)
type LoadAverageCollector struct{}

// NewLoadAverageCollector создает новый сборщик load average
func NewLoadAverageCollector() *LoadAverageCollector {
	return &LoadAverageCollector{}
}

// Name возвращает имя сборщика
func (c *LoadAverageCollector) Name() string {
	return collectorNameLoadAverage
}

// Collect собирает статистику load average из /proc/loadavg
func (c *LoadAverageCollector) Collect(ctx context.Context) (interface{}, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/loadavg: %w", err)
	}

	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return nil, fmt.Errorf("invalid loadavg format")
	}

	var stats LoadAverageStats
	if _, err := fmt.Sscanf(fields[0], "%f", &stats.Load1); err != nil {
		return nil, fmt.Errorf("failed to parse load1: %w", err)
	}
	if _, err := fmt.Sscanf(fields[1], "%f", &stats.Load5); err != nil {
		return nil, fmt.Errorf("failed to parse load5: %w", err)
	}
	if _, err := fmt.Sscanf(fields[2], "%f", &stats.Load15); err != nil {
		return nil, fmt.Errorf("failed to parse load15: %w", err)
	}

	return &stats, nil
}
