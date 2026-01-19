package manager

import (
	"context"
	"fmt"
	"sync"
	"system-monitoring/internal/collector"
	"system-monitoring/internal/config"
	"time"
)

// Manager управляет сборщиками статистики
type Manager struct {
	collectors  []collector.Collector
	statsChan   chan *collector.Stats
	enabled     map[string]bool
	collectTick *time.Ticker
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewManager создает новый менеджер
func NewManager(cfg *config.Config, statsChan chan *collector.Stats) *Manager {
	collectors := make([]collector.Collector, 0)
	enabled := make(map[string]bool)

	if cfg.Enabled.LoadAverage {
		collectors = append(collectors, collector.NewLoadAverageCollector())
		enabled["load_average"] = true
	}

	if cfg.Enabled.CPU {
		collectors = append(collectors, collector.NewCPUCollector())
		enabled["cpu"] = true
	}

	if cfg.Enabled.Disk {
		collectors = append(collectors, collector.NewDiskCollector())
		enabled["disk"] = true
	}

	if cfg.Enabled.Network {
		collectors = append(collectors, collector.NewNetworkCollector())
		enabled["network"] = true
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Manager{
		collectors: collectors,
		statsChan:  statsChan,
		enabled:    enabled,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start запускает сбор статистики
func (m *Manager) Start(collectInterval time.Duration) {
	m.collectTick = time.NewTicker(collectInterval)

	m.wg.Add(1)
	go m.collectLoop()
}

// Stop останавливает сбор статистики
func (m *Manager) Stop() {
	if m.collectTick != nil {
		m.collectTick.Stop()
	}
	m.cancel()
	m.wg.Wait()
}

// collectLoop выполняет периодический сбор статистики
func (m *Manager) collectLoop() {
	defer m.wg.Done()

	// Сбор сразу при старте
	m.collectOnce()

	for {
		select {
		case <-m.collectTick.C:
			m.collectOnce()
		case <-m.ctx.Done():
			return
		}
	}
}

// collectOnce выполняет один цикл сбора статистики
func (m *Manager) collectOnce() {
	stats := &collector.Stats{
		Timestamp: time.Now(),
	}

	// Конкурентный сбор статистики
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, col := range m.collectors {
		wg.Add(1)
		go func(c collector.Collector) {
			defer wg.Done()

			result, err := c.Collect(m.ctx)
			if err != nil {
				fmt.Printf("Error collecting %s: %v\n", c.Name(), err)
				return
			}

			mu.Lock()
			defer mu.Unlock()

			switch c.Name() {
			case "load_average":
				if la, ok := result.(*collector.LoadAverageStats); ok {
					stats.LoadAverage = la
				}
			case "cpu":
				if cpu, ok := result.(*collector.CPUStats); ok {
					stats.CPU = cpu
				}
			case "disk":
				if disk, ok := result.(*collector.DiskStats); ok {
					stats.Disk = disk
				}
			case "network":
				if net, ok := result.(*collector.NetworkStats); ok {
					stats.Network = net
				}
			}
		}(col)
	}

	wg.Wait()

	// Отправляет статистику в канал
	select {
	case m.statsChan <- stats:
	case <-m.ctx.Done():
		return
	default:
		// Пропуск, если канал переполнен
	}
}
