package integration

import (
	"context"
	"os"
	"system-monitoring/internal/aggregator"
	"system-monitoring/internal/collector"
	"system-monitoring/internal/config"
	"system-monitoring/internal/manager"
	"testing"
	"time"
)

func TestStatsCollection(t *testing.T) {
	// Пропуск теста, если не Linux
	if _, err := os.Stat("/proc/loadavg"); os.IsNotExist(err) {
		t.Skip("Skipping integration test: not Linux")
	}

	cfg := config.DefaultConfig()
	statsChan := make(chan *collector.Stats, 100)
	mgr := manager.NewManager(cfg, statsChan)

	// Запуск сбора статистики
	mgr.Start(1 * time.Second)

	// Ожидание нескольких сборов
	time.Sleep(3 * time.Second)

	// Проверка, что статистика собирается
	select {
	case stats := <-statsChan:
		if stats == nil {
			t.Fatal("Received nil stats")
		}
		if stats.LoadAverage == nil && cfg.Enabled.LoadAverage {
			t.Error("LoadAverage should be collected")
		}
		if stats.CPU == nil && cfg.Enabled.CPU {
			t.Error("CPU should be collected")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("No stats received within timeout")
	}

	mgr.Stop()
}

func TestAggregation(t *testing.T) {
	if _, err := os.Stat("/proc/loadavg"); os.IsNotExist(err) {
		t.Skip("Skipping integration test: not Linux")
	}

	enabled := map[string]bool{
		"load_average": true,
		"cpu":          true,
	}

	agg := NewAggregator(5, enabled)
	cfg := config.DefaultConfig()
	statsChan := make(chan *collector.Stats, 100)
	mgr := manager.NewManager(cfg, statsChan)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mgr.Start(1 * time.Second)

	// Сбор статистики в агрегатор
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case stats := <-statsChan:
				agg.Add(stats)
			}
		}
	}()

	// Ожидание накопления окна
	time.Sleep(6 * time.Second)

	avg := agg.GetAverage()
	if avg == nil {
		t.Fatal("GetAverage() returned nil after window period")
	}

	mgr.Stop()
}

func TestFileCreation(t *testing.T) {
	// Создание временного файла
	tmpFile := "/tmp/test_monitoring_file.txt"
	defer os.Remove(tmpFile)

	//nolint:gosec // Test file permissions
	if err := os.WriteFile(tmpFile, []byte("test data"), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Проверка, что файл создан
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Fatal("Test file was not created")
	}

	// Чтение файла
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	if string(data) != "test data" {
		t.Errorf("File content = %s, want test data", string(data))
	}
}

func TestSocketCreation(t *testing.T) {
	if _, err := os.Stat("/proc/net/tcp"); os.IsNotExist(err) {
		t.Skip("Skipping socket test: not Linux")
	}

	// Проверка возможности чтения информации о сокетах
	data, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		t.Fatalf("Failed to read /proc/net/tcp: %v", err)
	}

	if len(data) == 0 {
		t.Error("/proc/net/tcp is empty")
	}
}

// Вспомогательная функция для создания агрегатора в тестах
func NewAggregator(windowSeconds int, enabled map[string]bool) *aggregator.Aggregator {
	return aggregator.NewAggregator(windowSeconds, enabled)
}
