package aggregator

import (
	"system-monitoring/internal/collector"
	"testing"
	"time"
)

func TestAggregator_AddAndGetAverage(t *testing.T) {
	enabled := map[string]bool{
		"load_average": true,
		"cpu":          true,
		"disk":         true,
		"network":      true,
	}

	agg := NewAggregator(10, enabled)

	// Добавление нескольких снимков
	for i := 0; i < 5; i++ {
		stats := &collector.Stats{
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
			LoadAverage: &collector.LoadAverageStats{
				Load1:  float64(i) + 1.0,
				Load5:  float64(i) + 2.0,
				Load15: float64(i) + 3.0,
			},
			CPU: &collector.CPUStats{
				UserPercent:   float64(i) * 10.0,
				SystemPercent: float64(i) * 5.0,
				IdlePercent:   100.0 - float64(i)*15.0,
			},
		}
		agg.Add(stats)
		time.Sleep(10 * time.Millisecond)
	}

	// Получение усредненной статистики
	avg := agg.GetAverage()
	if avg == nil {
		t.Fatal("GetAverage() returned nil")
	}

	if avg.LoadAverage == nil {
		t.Fatal("LoadAverage should not be nil")
	}

	// Проверка, что значения усреднены
	if avg.LoadAverage.Load1 < 1.0 || avg.LoadAverage.Load1 > 5.0 {
		t.Errorf("Load1 = %.2f, want between 1.0 and 5.0", avg.LoadAverage.Load1)
	}

	if avg.CPU == nil {
		t.Fatal("CPU should not be nil")
	}

	if avg.CPU.UserPercent < 0 || avg.CPU.UserPercent > 100 {
		t.Errorf("UserPercent = %.2f, want 0-100", avg.CPU.UserPercent)
	}
}

func TestAggregator_Window(t *testing.T) {
	enabled := map[string]bool{
		"load_average": true,
	}

	agg := NewAggregator(2, enabled) // Окно 2 секунды

	// Добавление старого снимка
	oldStats := &collector.Stats{
		Timestamp: time.Now().Add(-5 * time.Second),
		LoadAverage: &collector.LoadAverageStats{
			Load1: 10.0,
		},
	}
	agg.Add(oldStats)

	// Добавление нового снимка
	newStats := &collector.Stats{
		Timestamp: time.Now(),
		LoadAverage: &collector.LoadAverageStats{
			Load1: 1.0,
		},
	}
	agg.Add(newStats)

	avg := agg.GetAverage()
	if avg == nil {
		t.Fatal("GetAverage() returned nil")
	}

	// Старый снимок должен быть исключен из окна
	if avg.LoadAverage.Load1 >= 10.0 {
		t.Errorf("Load1 = %.2f, should exclude old sample", avg.LoadAverage.Load1)
	}
}
