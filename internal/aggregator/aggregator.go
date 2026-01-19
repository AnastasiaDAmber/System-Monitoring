package aggregator

import (
	"sync"
	"system-monitoring/internal/collector"
	"time"
)

// Aggregator агрегирует статистику за временное окно
type Aggregator struct {
	mu         sync.RWMutex
	window     time.Duration
	samples    []Sample
	maxSamples int
	enabled    map[string]bool
}

// Sample представляет один снимок статистики
type Sample struct {
	Timestamp time.Time
	Stats     *collector.Stats
}

// NewAggregator создает новый агрегатор
func NewAggregator(windowSeconds int, enabled map[string]bool) *Aggregator {
	window := time.Duration(windowSeconds) * time.Second
	maxSamples := windowSeconds + 10

	return &Aggregator{
		window:     window,
		maxSamples: maxSamples,
		enabled:    enabled,
		samples:    make([]Sample, 0, maxSamples),
	}
}

// Add добавляет новый снимок статистики
func (a *Aggregator) Add(stats *collector.Stats) {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()

	// Добавление нового снимка
	a.samples = append(a.samples, Sample{
		Timestamp: now,
		Stats:     stats,
	})

	// Удаление старых снимков, выходящих за пределы окна
	cutoff := now.Add(-a.window)
	validStart := 0
	for i, sample := range a.samples {
		if sample.Timestamp.After(cutoff) {
			validStart = i
			break
		}
	}

	if validStart > 0 {
		a.samples = a.samples[validStart:]
	}

	// Ограничение количества снимков
	if len(a.samples) > a.maxSamples {
		a.samples = a.samples[len(a.samples)-a.maxSamples:]
	}
}

// GetAverage возвращает усредненную статистику за окно
func (a *Aggregator) GetAverage() *collector.Stats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if len(a.samples) == 0 {
		return nil
	}

	now := time.Now()
	cutoff := now.Add(-a.window)

	// Фильтрация снимков, попадающих в окно
	validSamples := make([]Sample, 0)
	for _, sample := range a.samples {
		if sample.Timestamp.After(cutoff) {
			validSamples = append(validSamples, sample)
		}
	}

	if len(validSamples) == 0 {
		return nil
	}

	// Агрегация статистики
	avg := &collector.Stats{
		Timestamp: now,
	}

	// Усреднение Load Average
	if a.enabled["load_average"] {
		avg.LoadAverage = a.averageLoadAverage(validSamples)
	}

	// Усреднение CPU
	if a.enabled["cpu"] {
		avg.CPU = a.averageCPU(validSamples)
	}

	// Усреднение Disk
	if a.enabled["disk"] {
		avg.Disk = a.averageDisk(validSamples)
	}

	// Усреднение Network
	if a.enabled["network"] {
		avg.Network = a.averageNetwork(validSamples)
	}

	return avg
}

// averageLoadAverage усредняет load average
func (a *Aggregator) averageLoadAverage(samples []Sample) *collector.LoadAverageStats {
	if len(samples) == 0 {
		return nil
	}

	var load1, load5, load15 float64
	count := 0

	for _, sample := range samples {
		if sample.Stats.LoadAverage != nil {
			load1 += sample.Stats.LoadAverage.Load1
			load5 += sample.Stats.LoadAverage.Load5
			load15 += sample.Stats.LoadAverage.Load15
			count++
		}
	}

	if count == 0 {
		return nil
	}

	return &collector.LoadAverageStats{
		Load1:  load1 / float64(count),
		Load5:  load5 / float64(count),
		Load15: load15 / float64(count),
	}
}

// averageCPU усредняет CPU статистику
func (a *Aggregator) averageCPU(samples []Sample) *collector.CPUStats {
	if len(samples) == 0 {
		return nil
	}

	var user, system, idle float64
	count := 0

	for _, sample := range samples {
		if sample.Stats.CPU != nil {
			user += sample.Stats.CPU.UserPercent
			system += sample.Stats.CPU.SystemPercent
			idle += sample.Stats.CPU.IdlePercent
			count++
		}
	}

	if count == 0 {
		return nil
	}

	return &collector.CPUStats{
		UserPercent:   user / float64(count),
		SystemPercent: system / float64(count),
		IdlePercent:   idle / float64(count),
	}
}

// averageDisk усредняет статистику дисков
func (a *Aggregator) averageDisk(samples []Sample) *collector.DiskStats {
	if len(samples) == 0 {
		return nil
	}

	var tps, kbPerSec float64
	count := 0
	filesystemsMap := make(map[string][]collector.FilesystemInfo)

	for _, sample := range samples {
		if sample.Stats.Disk != nil {
			if sample.Stats.Disk.IO != nil {
				tps += sample.Stats.Disk.IO.TPS
				kbPerSec += sample.Stats.Disk.IO.KBPerSec
				count++
			}

			// Сбор информации о файловых системах
			for _, fs := range sample.Stats.Disk.Filesystems {
				filesystemsMap[fs.MountPoint] = append(filesystemsMap[fs.MountPoint], fs)
			}
		}
	}

	diskStats := &collector.DiskStats{
		Filesystems: make([]collector.FilesystemInfo, 0),
	}

	if count > 0 {
		diskStats.IO = &collector.DiskIOStats{
			TPS:      tps / float64(count),
			KBPerSec: kbPerSec / float64(count),
		}
	}

	// Усреднение файловых систем
	for mountPoint, fsList := range filesystemsMap {
		if len(fsList) == 0 {
			continue
		}

		var usedMB, usedInodes int64
		var usedPercent, usedInodesPercent float64

		for _, fs := range fsList {
			usedMB += fs.UsedMB
			usedInodes += fs.UsedInodes
			usedPercent += fs.UsedPercent
			usedInodesPercent += fs.UsedInodesPercent
		}

		diskStats.Filesystems = append(diskStats.Filesystems, collector.FilesystemInfo{
			MountPoint:        mountPoint,
			UsedMB:            usedMB / int64(len(fsList)),
			UsedInodes:        usedInodes / int64(len(fsList)),
			UsedPercent:       usedPercent / float64(len(fsList)),
			UsedInodesPercent: usedInodesPercent / float64(len(fsList)),
		})
	}

	return diskStats
}

// averageNetwork усредняет статистику сети
func (a *Aggregator) averageNetwork(samples []Sample) *collector.NetworkStats {
	if len(samples) == 0 {
		return nil
	}

	networkStats := &collector.NetworkStats{
		Protocols:      make([]collector.ProtocolStat, 0),
		Traffic:        make([]collector.TrafficStat, 0),
		Listening:      make([]collector.ListeningSocket, 0),
		TCPConnections: &collector.TCPConnectionStats{},
	}

	// Для протоколов и трафика берем последний снимок (они уже агрегированы)
	if len(samples) > 0 {
		lastSample := samples[len(samples)-1]
		if lastSample.Stats.Network != nil {
			networkStats.Protocols = lastSample.Stats.Network.Protocols
			networkStats.Traffic = lastSample.Stats.Network.Traffic
			networkStats.Listening = lastSample.Stats.Network.Listening
		}
	}

	// Усреднение TCP соединений
	var established, finWait, synRecv, timeWait, closeWait, other int32
	count := 0

	for _, sample := range samples {
		if sample.Stats.Network == nil || sample.Stats.Network.TCPConnections == nil {
			continue
		}
		established += sample.Stats.Network.TCPConnections.Established
		finWait += sample.Stats.Network.TCPConnections.FinWait
		synRecv += sample.Stats.Network.TCPConnections.SynRecv
		timeWait += sample.Stats.Network.TCPConnections.TimeWait
		closeWait += sample.Stats.Network.TCPConnections.CloseWait
		other += sample.Stats.Network.TCPConnections.Other
		count++
	}

	if count > 0 {
		networkStats.TCPConnections = &collector.TCPConnectionStats{
			Established: established / int32(count),
			FinWait:     finWait / int32(count),
			SynRecv:     synRecv / int32(count),
			TimeWait:    timeWait / int32(count),
			CloseWait:   closeWait / int32(count),
			Other:       other / int32(count),
		}
	}

	return networkStats
}
