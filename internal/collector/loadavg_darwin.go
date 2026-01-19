//go:build darwin

package collector

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// LoadAverageCollector собирает статистику средней загрузки системы (macOS)
type LoadAverageCollector struct{}

// NewLoadAverageCollector создает новый сборщик load average
func NewLoadAverageCollector() *LoadAverageCollector {
	return &LoadAverageCollector{}
}

// Name возвращает имя сборщика
func (c *LoadAverageCollector) Name() string {
	return collectorNameLoadAverage
}

// Collect собирает статистику load average через sysctl (macOS)
func (c *LoadAverageCollector) Collect(ctx context.Context) (interface{}, error) {
	cmd := exec.CommandContext(ctx, "sysctl", "-n", "vm.loadavg")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run sysctl: %w", err)
	}

	// Формат: { 1.23 2.34 3.45 }
	line := strings.TrimSpace(string(output))
	line = strings.Trim(line, "{}")
	fields := strings.Fields(line)

	if len(fields) < 3 {
		return nil, fmt.Errorf("invalid loadavg format: %s", line)
	}

	var stats LoadAverageStats
	if load1, err := strconv.ParseFloat(fields[0], 64); err == nil {
		stats.Load1 = load1
	} else {
		return nil, fmt.Errorf("failed to parse load1: %w", err)
	}

	if load5, err := strconv.ParseFloat(fields[1], 64); err == nil {
		stats.Load5 = load5
	} else {
		return nil, fmt.Errorf("failed to parse load5: %w", err)
	}

	if load15, err := strconv.ParseFloat(fields[2], 64); err == nil {
		stats.Load15 = load15
	} else {
		return nil, fmt.Errorf("failed to parse load15: %w", err)
	}

	return &stats, nil
}
