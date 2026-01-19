package collector

import (
	"context"
	"os"
	"testing"
)

func TestLoadAverageCollector_Collect(t *testing.T) {
	// Проверка доступности /proc/loadavg (только на Linux)
	if _, err := os.Stat("/proc/loadavg"); os.IsNotExist(err) {
		t.Skip("Skipping test: /proc/loadavg not available (not Linux?)")
	}

	collector := NewLoadAverageCollector()
	ctx := context.Background()

	result, err := collector.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}

	stats, ok := result.(*LoadAverageStats)
	if !ok {
		t.Fatalf("Collect() returned wrong type")
	}

	if stats.Load1 < 0 || stats.Load5 < 0 || stats.Load15 < 0 {
		t.Errorf("Load average values should be non-negative, got Load1=%.2f, Load5=%.2f, Load15=%.2f",
			stats.Load1, stats.Load5, stats.Load15)
	}
}

func TestLoadAverageCollector_Name(t *testing.T) {
	collector := NewLoadAverageCollector()
	if collector.Name() != "load_average" {
		t.Errorf("Name() = %v, want load_average", collector.Name())
	}
}
