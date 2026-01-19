package collector

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// CPUCollector собирает статистику CPU
type CPUCollector struct {
	lastCPU  CPUInfo
	lastTime time.Time
}

// CPUInfo содержит информацию о CPU
type CPUInfo struct {
	User      uint64
	Nice      uint64
	System    uint64
	Idle      uint64
	Iowait    uint64
	Irq       uint64
	Softirq   uint64
	Steal     uint64
	Guest     uint64
	GuestNice uint64
}

// NewCPUCollector создает новый сборщик CPU
func NewCPUCollector() *CPUCollector {
	return &CPUCollector{}
}

// Name возвращает имя сборщика
func (c *CPUCollector) Name() string {
	return collectorNameCPU
}

// Collect собирает статистику CPU
func (c *CPUCollector) Collect(ctx context.Context) (interface{}, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/stat: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	var cpuLine string
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu ") {
			cpuLine = line
			break
		}
	}

	if cpuLine == "" {
		return nil, fmt.Errorf("cpu line not found in /proc/stat")
	}

	fields := strings.Fields(cpuLine)
	if len(fields) < 8 {
		return nil, fmt.Errorf("invalid cpu stat format")
	}

	var cpu CPUInfo
	if _, err := fmt.Sscanf(cpuLine, "cpu %d %d %d %d %d %d %d %d %d %d",
		&cpu.User, &cpu.Nice, &cpu.System, &cpu.Idle,
		&cpu.Iowait, &cpu.Irq, &cpu.Softirq, &cpu.Steal,
		&cpu.Guest, &cpu.GuestNice); err != nil {
		return nil, fmt.Errorf("failed to parse cpu stats: %w", err)
	}

	now := time.Now()

	if c.lastTime.IsZero() {
		c.lastCPU = cpu
		c.lastTime = now
		return &CPUStats{
			UserPercent:   0,
			SystemPercent: 0,
			IdlePercent:   100,
		}, nil
	}

	// Вычисление разницы
	deltaTime := now.Sub(c.lastTime).Seconds()
	if deltaTime <= 0 {
		return &CPUStats{
			UserPercent:   0,
			SystemPercent: 0,
			IdlePercent:   100,
		}, nil
	}

	totalDiff := (cpu.User + cpu.Nice + cpu.System + cpu.Idle +
		cpu.Iowait + cpu.Irq + cpu.Softirq + cpu.Steal +
		cpu.Guest + cpu.GuestNice) -
		(c.lastCPU.User + c.lastCPU.Nice + c.lastCPU.System + c.lastCPU.Idle +
			c.lastCPU.Iowait + c.lastCPU.Irq + c.lastCPU.Softirq + c.lastCPU.Steal +
			c.lastCPU.Guest + c.lastCPU.GuestNice)

	if totalDiff == 0 {
		c.lastCPU = cpu
		c.lastTime = now
		return &CPUStats{
			UserPercent:   0,
			SystemPercent: 0,
			IdlePercent:   100,
		}, nil
	}

	userDiff := (cpu.User + cpu.Nice) - (c.lastCPU.User + c.lastCPU.Nice)
	systemDiff := cpu.System - c.lastCPU.System
	idleDiff := cpu.Idle - c.lastCPU.Idle

	userPercent := float64(userDiff) * 100.0 / float64(totalDiff)
	systemPercent := float64(systemDiff) * 100.0 / float64(totalDiff)
	idlePercent := float64(idleDiff) * 100.0 / float64(totalDiff)

	c.lastCPU = cpu
	c.lastTime = now

	return &CPUStats{
		UserPercent:   userPercent,
		SystemPercent: systemPercent,
		IdlePercent:   idlePercent,
	}, nil
}
