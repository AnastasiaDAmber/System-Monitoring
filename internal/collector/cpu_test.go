package collector

import (
	"context"
	"os"
	"testing"
)

func TestCPUCollector_Collect(t *testing.T) {
	// Проверка доступности /proc/stat (только на Linux)
	if _, err := os.Stat("/proc/stat"); os.IsNotExist(err) {
		t.Skip("Skipping test: /proc/stat not available (not Linux?)")
	}

	collector := NewCPUCollector()
	ctx := context.Background()

	// Первый сбор
	result1, err := collector.Collect(ctx)
	if err != nil {
		t.Fatalf("First Collect() error = %v", err)
	}

	stats1, ok := result1.(*CPUStats)
	if !ok {
		t.Fatalf("Collect() returned wrong type")
	}

	// Второй сбор (должен дать реальные значения)
	result2, err := collector.Collect(ctx)
	if err != nil {
		t.Fatalf("Second Collect() error = %v", err)
	}

	stats2, ok := result2.(*CPUStats)
	if !ok {
		t.Fatalf("Collect() returned wrong type")
	}

	// Проверка, что значения в разумных пределах
	if stats2.UserPercent < 0 || stats2.UserPercent > 100 {
		t.Errorf("UserPercent = %.2f, want 0-100", stats2.UserPercent)
	}
	if stats2.SystemPercent < 0 || stats2.SystemPercent > 100 {
		t.Errorf("SystemPercent = %.2f, want 0-100", stats2.SystemPercent)
	}
	if stats2.IdlePercent < 0 || stats2.IdlePercent > 100 {
		t.Errorf("IdlePercent = %.2f, want 0-100", stats2.IdlePercent)
	}

	// Проверка, что сумма примерно равна 100%
	total := stats2.UserPercent + stats2.SystemPercent + stats2.IdlePercent
	if total < 90 || total > 110 {
		t.Errorf("Total CPU percent = %.2f, want ~100", total)
	}

	_ = stats1 // Используем, чтобы избежать ошибки компиляции
}

func TestCPUCollector_Name(t *testing.T) {
	collector := NewCPUCollector()
	if collector.Name() != "cpu" {
		t.Errorf("Name() = %v, want cpu", collector.Name())
	}
}
