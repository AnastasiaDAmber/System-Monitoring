package collector

import (
	"context"
	"time"
)

const (
	collectorNameLoadAverage = "load_average"
	collectorNameCPU         = "cpu"
)

// Stats представляет собранную статистику
type Stats struct {
	Timestamp   time.Time
	LoadAverage *LoadAverageStats
	CPU         *CPUStats
	Disk        *DiskStats
	Network     *NetworkStats
}

// LoadAverageStats содержит статистику средней загрузки
type LoadAverageStats struct {
	Load1  float64
	Load5  float64
	Load15 float64
}

// CPUStats содержит статистику CPU
type CPUStats struct {
	UserPercent   float64
	SystemPercent float64
	IdlePercent   float64
}

// DiskStats содержит статистику дисков
type DiskStats struct {
	IO          *DiskIOStats
	Filesystems []FilesystemInfo
}

// DiskIOStats содержит I/O статистику
type DiskIOStats struct {
	TPS      float64
	KBPerSec float64
}

// FilesystemInfo содержит информацию о файловой системе
type FilesystemInfo struct {
	MountPoint        string
	UsedMB            int64
	UsedPercent       float64
	UsedInodes        int64
	UsedInodesPercent float64
}

// NetworkStats содержит статистику сети
type NetworkStats struct {
	Protocols      []ProtocolStat
	Traffic        []TrafficStat
	Listening      []ListeningSocket
	TCPConnections *TCPConnectionStats
}

// ProtocolStat содержит статистику по протоколу
type ProtocolStat struct {
	Protocol string
	Bytes    int64
	Percent  float64
}

// TrafficStat содержит статистику по трафику
type TrafficStat struct {
	Source      string
	Destination string
	Protocol    string
	BytesPerSec float64
}

// ListeningSocket содержит информацию о слушающем сокете
type ListeningSocket struct {
	Command  string
	PID      int32
	User     string
	Protocol string
	Port     int32
}

// TCPConnectionStats содержит статистику TCP соединений
type TCPConnectionStats struct {
	Established int32
	FinWait     int32
	SynRecv     int32
	TimeWait    int32
	CloseWait   int32
	Other       int32
}

// Collector интерфейс для сборщиков статистики
type Collector interface {
	Collect(ctx context.Context) (interface{}, error)
	Name() string
}
