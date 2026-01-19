package collector

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// DiskCollector собирает статистику дисков
type DiskCollector struct {
	lastIOStat map[string]IOStatData
	lastTime   time.Time
}

// IOStatData содержит данные I/O статистики
type IOStatData struct {
	ReadSectors  uint64
	WriteSectors uint64
	Reads        uint64
	Writes       uint64
}

// NewDiskCollector создает новый сборщик дисков
func NewDiskCollector() *DiskCollector {
	return &DiskCollector{
		lastIOStat: make(map[string]IOStatData),
	}
}

// Name возвращает имя сборщика
func (c *DiskCollector) Name() string {
	return "disk"
}

// Collect собирает статистику дисков
func (c *DiskCollector) Collect(ctx context.Context) (interface{}, error) {
	stats := &DiskStats{
		Filesystems: make([]FilesystemInfo, 0),
	}

	// Сбор информации о файловых системах
	if err := c.collectFilesystems(ctx, stats); err != nil {
		return nil, fmt.Errorf("failed to collect filesystems: %w", err)
	}

	// Сбор I/O статистики
	if err := c.collectIOStats(ctx, stats); err != nil {
		// Если iostat недоступен, продолжаем без I/O статистики
		stats.IO = &DiskIOStats{TPS: 0, KBPerSec: 0}
	}

	return stats, nil
}

// collectFilesystems собирает информацию о файловых системах
func (c *DiskCollector) collectFilesystems(ctx context.Context, stats *DiskStats) error {
	// Используем df -k для получения информации о дисках
	cmd := exec.CommandContext(ctx, "df", "-k")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to run df -k: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue // Пропуск заголовка и пустых строк
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		mountPoint := fields[5]
		// Пропуск специальных файловых систем
		if strings.HasPrefix(mountPoint, "/dev") ||
			strings.HasPrefix(mountPoint, "/proc") ||
			strings.HasPrefix(mountPoint, "/sys") ||
			strings.HasPrefix(mountPoint, "/run") {
			continue
		}

		usedKB, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			continue
		}
		availKB, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			continue
		}
		totalKB := usedKB + availKB

		usedMB := usedKB / 1024
		usedPercent := float64(usedKB) * 100.0 / float64(totalKB)

		// Получение информации об inode
		fsInfo := FilesystemInfo{
			MountPoint:  mountPoint,
			UsedMB:      usedMB,
			UsedPercent: usedPercent,
		}

		// Сбор информации об inode через df -i
		if inodeInfo := c.getInodeInfo(ctx, mountPoint); inodeInfo != nil {
			fsInfo.UsedInodes = inodeInfo.Used
			fsInfo.UsedInodesPercent = inodeInfo.Percent
		}

		stats.Filesystems = append(stats.Filesystems, fsInfo)
	}

	return nil
}

// InodeInfo содержит информацию об inode
type InodeInfo struct {
	Used    int64
	Percent float64
}

// getInodeInfo получает информацию об inode для файловой системы
func (c *DiskCollector) getInodeInfo(ctx context.Context, mountPoint string) *InodeInfo {
	cmd := exec.CommandContext(ctx, "df", "-i", mountPoint)
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return nil
	}

	fields := strings.Fields(lines[1])
	if len(fields) < 5 {
		return nil
	}

	used, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return nil
	}

	avail, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return nil
	}

	total := used + avail
	if total == 0 {
		return nil
	}

	percent := float64(used) * 100.0 / float64(total)

	return &InodeInfo{
		Used:    used,
		Percent: percent,
	}
}

// collectIOStats собирает I/O статистику через /proc/diskstats
//
//nolint:gocyclo // Сложная логика парсинга /proc/diskstats
func (c *DiskCollector) collectIOStats(ctx context.Context, stats *DiskStats) error {
	data, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return fmt.Errorf("failed to read /proc/diskstats: %w", err)
	}

	now := time.Now()
	lines := strings.Split(string(data), "\n")

	var totalReads, totalWrites, totalReadSectors, totalWriteSectors uint64
	currentIOStat := make(map[string]IOStatData)

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 14 {
			continue
		}

		device := fields[2]
		// Пропуск loop и ram устройств
		if strings.HasPrefix(device, "loop") || strings.HasPrefix(device, "ram") {
			continue
		}

		reads, err := strconv.ParseUint(fields[3], 10, 64)
		if err != nil {
			continue
		}
		readMerges, err := strconv.ParseUint(fields[4], 10, 64)
		if err != nil {
			continue
		}
		readSectors, err := strconv.ParseUint(fields[5], 10, 64)
		if err != nil {
			continue
		}
		writes, err := strconv.ParseUint(fields[7], 10, 64)
		if err != nil {
			continue
		}
		writeMerges, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			continue
		}
		writeSectors, err := strconv.ParseUint(fields[9], 10, 64)
		if err != nil {
			continue
		}

		currentIOStat[device] = IOStatData{
			ReadSectors:  readSectors,
			WriteSectors: writeSectors,
			Reads:        reads + readMerges,
			Writes:       writes + writeMerges,
		}

		totalReads += reads + readMerges
		totalWrites += writes + writeMerges
		totalReadSectors += readSectors
		totalWriteSectors += writeSectors
	}

	if c.lastTime.IsZero() {
		c.lastIOStat = currentIOStat
		c.lastTime = now
		stats.IO = &DiskIOStats{TPS: 0, KBPerSec: 0}
		return nil
	}

	deltaTime := now.Sub(c.lastTime).Seconds()
	if deltaTime == 0 {
		deltaTime = 1.0
	}

	var totalReadsDiff, totalWritesDiff, totalReadSectorsDiff, totalWriteSectorsDiff uint64

	for device, current := range currentIOStat {
		last, exists := c.lastIOStat[device]
		if !exists {
			totalReadsDiff += current.Reads
			totalWritesDiff += current.Writes
			totalReadSectorsDiff += current.ReadSectors
			totalWriteSectorsDiff += current.WriteSectors
			continue
		}

		if current.Reads > last.Reads {
			totalReadsDiff += current.Reads - last.Reads
		}
		if current.Writes > last.Writes {
			totalWritesDiff += current.Writes - last.Writes
		}
		if current.ReadSectors > last.ReadSectors {
			totalReadSectorsDiff += current.ReadSectors - last.ReadSectors
		}
		if current.WriteSectors > last.WriteSectors {
			totalWriteSectorsDiff += current.WriteSectors - last.WriteSectors
		}
	}

	tps := float64(totalReadsDiff+totalWritesDiff) / deltaTime
	kbPerSec := float64(totalReadSectorsDiff+totalWriteSectorsDiff) * 512.0 / 1024.0 / deltaTime

	c.lastIOStat = currentIOStat
	c.lastTime = now

	stats.IO = &DiskIOStats{
		TPS:      tps,
		KBPerSec: kbPerSec,
	}

	return nil
}
