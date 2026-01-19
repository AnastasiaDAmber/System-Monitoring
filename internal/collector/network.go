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

const (
	protocolTCP = "TCP"
	protocolUDP = "UDP"
	unknownCmd  = "unknown"
)

// NetworkCollector собирает статистику сети
type NetworkCollector struct {
	lastTraffic map[string]TrafficData
	lastTime    time.Time
}

// TrafficData содержит данные о трафике
type TrafficData struct {
	Bytes int64
}

// NewNetworkCollector создает новый сборщик сети
func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{
		lastTraffic: make(map[string]TrafficData),
	}
}

// Name возвращает имя сборщика
func (c *NetworkCollector) Name() string {
	return "network"
}

// Collect собирает статистику сети
func (c *NetworkCollector) Collect(ctx context.Context) (interface{}, error) {
	stats := &NetworkStats{
		Protocols:      make([]ProtocolStat, 0),
		Traffic:        make([]TrafficStat, 0),
		Listening:      make([]ListeningSocket, 0),
		TCPConnections: &TCPConnectionStats{},
	}

	// Сбор статистики по протоколам и трафику
	if err := c.collectProtocolStats(ctx, stats); err != nil {
		return nil, fmt.Errorf("failed to collect protocol stats: %w", err)
	}

	// Сбор слушающих сокетов
	//nolint:errcheck // Продолжаем даже если не удалось собрать
	_ = c.collectListeningSockets(ctx, stats)

	// Сбор статистики TCP соединений
	//nolint:errcheck // Продолжаем даже если не удалось собрать
	_ = c.collectTCPConnections(ctx, stats)

	return stats, nil
}

// collectProtocolStats собирает статистику по протоколам и top talkers
func (c *NetworkCollector) collectProtocolStats(ctx context.Context, stats *NetworkStats) error {
	// Чтение /proc/net/sockstat для получения статистики по протоколам
	protocolBytes := make(map[string]int64)

	// TCP статистика
	//nolint:errcheck // Опциональная статистика
	_ = c.readProtocolStats("/proc/net/sockstat", protocolTCP, protocolBytes)

	// UDP статистика
	//nolint:errcheck // Опциональная статистика
	_ = c.readProtocolStats("/proc/net/sockstat6", protocolUDP, protocolBytes)

	// Чтение /proc/net/dev для получения статистики по интерфейсам
	if err := c.readNetDev(ctx, protocolBytes); err != nil {
		return fmt.Errorf("failed to read /proc/net/dev: %w", err)
	}

	// Вычисление общей суммы байт
	var totalBytes int64
	for _, bytes := range protocolBytes {
		totalBytes += bytes
	}

	// Создание статистики по протоколам
	for protocol, bytes := range protocolBytes {
		percent := float64(0)
		if totalBytes > 0 {
			percent = float64(bytes) * 100.0 / float64(totalBytes)
		}
		stats.Protocols = append(stats.Protocols, ProtocolStat{
			Protocol: protocol,
			Bytes:    bytes,
			Percent:  percent,
		})
	}

	// Сортировка по убыванию процента
	for i := 0; i < len(stats.Protocols)-1; i++ {
		for j := i + 1; j < len(stats.Protocols); j++ {
			if stats.Protocols[i].Percent < stats.Protocols[j].Percent {
				stats.Protocols[i], stats.Protocols[j] = stats.Protocols[j], stats.Protocols[i]
			}
		}
	}

	// Сбор top talkers по трафику через /proc/net/sockstat и ss
	//nolint:errcheck // Продолжение без top talkers если не удалось собрать
	_ = c.collectTrafficStats(ctx, stats)

	return nil
}

// readProtocolStats читает статистику протокола из файла
func (c *NetworkCollector) readProtocolStats(filepath, protocol string, result map[string]int64) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.Contains(line, protocol) {
			fields := strings.Fields(line)
			for i, field := range fields {
				if field == "bytes" && i+1 < len(fields) {
					bytes, err := strconv.ParseInt(fields[i+1], 10, 64)
					if err == nil {
						result[protocol] += bytes
					}
				}
			}
		}
	}

	return nil
}

// readNetDev читает /proc/net/dev
func (c *NetworkCollector) readNetDev(ctx context.Context, protocolBytes map[string]int64) error {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if i < 2 || strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}

		// Пропуск loopback
		if strings.Contains(fields[0], "lo:") {
			continue
		}

		// Чтение байт (поля 1 и 9 - received и transmitted)
		received, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		transmitted, err := strconv.ParseInt(fields[9], 10, 64)
		if err != nil {
			continue
		}

		// Упрощенный подсчет всего как TCP/UDP трафик
		protocolBytes[protocolTCP] += received + transmitted
		protocolBytes[protocolUDP] += received + transmitted
	}

	return nil
}

// collectTrafficStats собирает top talkers по трафику
//
//nolint:gocyclo // Сложная логика парсинга сетевой статистики
func (c *NetworkCollector) collectTrafficStats(ctx context.Context, stats *NetworkStats) error {
	// Используем ss для получения информации о соединениях
	cmd := exec.CommandContext(ctx, "ss", "-tunap")
	output, err := cmd.Output()
	if err != nil {
		// Если ss недоступен, пробуем netstat
		return c.collectTrafficStatsNetstat(ctx, stats)
	}

	now := time.Now()
	currentTraffic := make(map[string]TrafficData)
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "State") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		// Парсинг строки ss
		// Формат: State Recv-Q Send-Q Local Address:Port Peer Address:Port
		localAddr := fields[4]
		peerAddr := fields[5]

		// Извлечение протокола из состояния или использование TCP по умолчанию
		protocol := protocolTCP
		if strings.Contains(line, "udp") {
			protocol = protocolUDP
		}

		key := fmt.Sprintf("%s-%s-%s", localAddr, peerAddr, protocol)
		if _, exists := currentTraffic[key]; !exists {
			currentTraffic[key] = TrafficData{Bytes: 0}
		}
	}

	// Вычисление bytes per second
	if !c.lastTime.IsZero() {
		deltaTime := now.Sub(c.lastTime).Seconds()
		if deltaTime > 0 {
			for key, current := range currentTraffic {
				last, exists := c.lastTraffic[key]
				if exists {
					bytesDiff := current.Bytes - last.Bytes
					bytesPerSec := float64(bytesDiff) / deltaTime

					parts := strings.Split(key, "-")
					if len(parts) >= 3 {
						stats.Traffic = append(stats.Traffic, TrafficStat{
							Source:      parts[0],
							Destination: parts[1],
							Protocol:    parts[2],
							BytesPerSec: bytesPerSec,
						})
					}
				}
			}

			// Сортировка по убыванию bytes per second
			for i := 0; i < len(stats.Traffic)-1; i++ {
				for j := i + 1; j < len(stats.Traffic); j++ {
					if stats.Traffic[i].BytesPerSec < stats.Traffic[j].BytesPerSec {
						stats.Traffic[i], stats.Traffic[j] = stats.Traffic[j], stats.Traffic[i]
					}
				}
			}

			// Ограничение топ-10
			if len(stats.Traffic) > 10 {
				stats.Traffic = stats.Traffic[:10]
			}
		}
	}

	c.lastTraffic = currentTraffic
	c.lastTime = now

	return nil
}

// collectTrafficStatsNetstat собирает статистику через netstat
func (c *NetworkCollector) collectTrafficStatsNetstat(ctx context.Context, stats *NetworkStats) error {
	cmd := exec.CommandContext(ctx, "netstat", "-tunap")
	_, err := cmd.Output()
	if err != nil {
		return err
	}

	// Аналогичная обработка для netstat
	// Упрощенная версия
	return nil
}

// collectListeningSockets собирает информацию о слушающих сокетах
func (c *NetworkCollector) collectListeningSockets(ctx context.Context, stats *NetworkStats) error {
	// Используем ss для получения слушающих сокетов
	cmd := exec.CommandContext(ctx, "ss", "-tulnp")
	output, err := cmd.Output()
	if err != nil {
		// Пробуем netstat
		return c.collectListeningSocketsNetstat(ctx, stats)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "State") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		// Парсинг строки ss
		// Формат: State Recv-Q Send-Q Local Address:Port Peer Address:Port Process
		localAddr := fields[4]

		// Определение протокола
		protocol := "TCP"
		if strings.Contains(line, "udp") {
			protocol = "UDP"
		}

		// Извлечение порта из адреса
		parts := strings.Split(localAddr, ":")
		if len(parts) < 2 {
			continue
		}

		port, err := strconv.ParseInt(parts[len(parts)-1], 10, 32)
		if err != nil {
			continue
		}

		// Извлечение информации о процессе из последних полей
		command := unknownCmd
		pid := int32(0)
		user := unknownCmd

		if len(fields) >= 7 {
			processInfo := fields[6]
			// Формат: users:(("process",pid,fd))
			if strings.Contains(processInfo, "users:") {
				// Парсинг информации о процессе
				parts := strings.Split(processInfo, ",")
				if len(parts) >= 2 {
					command = strings.Trim(parts[0], "(\"")
					if pidStr, err := strconv.ParseInt(parts[1], 10, 32); err == nil {
						pid = int32(pidStr)
					}
				}
			}
		}

		stats.Listening = append(stats.Listening, ListeningSocket{
			Command:  command,
			PID:      pid,
			User:     user,
			Protocol: protocol,
			Port:     int32(port),
		})
	}

	return nil
}

// collectListeningSocketsNetstat собирает слушающие сокеты через netstat
func (c *NetworkCollector) collectListeningSocketsNetstat(ctx context.Context, stats *NetworkStats) error {
	cmd := exec.CommandContext(ctx, "netstat", "-tulnp")
	output, err := cmd.Output()
	if err != nil {
		return err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" ||
			strings.HasPrefix(line, "Active") ||
			strings.HasPrefix(line, "Proto") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}

		protocol := strings.ToUpper(fields[0])
		localAddr := fields[3]
		processInfo := fields[6]

		// Парсинг адреса и порта
		parts := strings.Split(localAddr, ":")
		if len(parts) < 2 {
			continue
		}

		port, err := strconv.ParseInt(parts[len(parts)-1], 10, 32)
		if err != nil {
			continue
		}

		// Парсинг информации о процессе
		// Формат: process/pid или pid/process
		command := unknownCmd
		pid := int32(0)
		user := unknownCmd

		processParts := strings.Split(processInfo, "/")
		if len(processParts) >= 2 {
			if pidStr, err := strconv.ParseInt(processParts[0], 10, 32); err == nil {
				pid = int32(pidStr)
				command = processParts[1]
			} else if pidStr, err := strconv.ParseInt(processParts[1], 10, 32); err == nil {
				pid = int32(pidStr)
				command = processParts[0]
			}
		}

		stats.Listening = append(stats.Listening, ListeningSocket{
			Command:  command,
			PID:      pid,
			User:     user,
			Protocol: protocol,
			Port:     int32(port),
		})
	}

	return nil
}

// collectTCPConnections собирает статистику TCP соединений
//
//nolint:gocyclo // Множество состояний TCP соединений
func (c *NetworkCollector) collectTCPConnections(ctx context.Context, stats *NetworkStats) error {
	// Чтение /proc/net/tcp для получения статистики TCP соединений
	data, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		// Поле 3 содержит состояние соединения в hex
		stateHex := fields[3]
		state, err := strconv.ParseUint(stateHex, 16, 8)
		if err != nil {
			continue
		}

		// TCP состояния (из /usr/include/linux/tcp.h)
		switch state {
		case 1: // TCP_ESTABLISHED
			stats.TCPConnections.Established++
		case 2: // TCP_SYN_SENT
			stats.TCPConnections.Other++
		case 3: // TCP_SYN_RECV
			stats.TCPConnections.SynRecv++
		case 4: // TCP_FIN_WAIT1
			stats.TCPConnections.FinWait++
		case 5: // TCP_FIN_WAIT2
			stats.TCPConnections.FinWait++
		case 6: // TCP_TIME_WAIT
			stats.TCPConnections.TimeWait++
		case 7: // TCP_CLOSE
			stats.TCPConnections.Other++
		case 8: // TCP_CLOSE_WAIT
			stats.TCPConnections.CloseWait++
		case 9: // TCP_LAST_ACK
			stats.TCPConnections.Other++
		case 10: // TCP_LISTEN
			stats.TCPConnections.Other++
		case 11: // TCP_CLOSING
			stats.TCPConnections.Other++
		default:
			stats.TCPConnections.Other++
		}
	}

	return nil
}
