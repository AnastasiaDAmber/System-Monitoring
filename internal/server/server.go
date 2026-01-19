package server

import (
	"context"
	"fmt"
	"sync"
	"system-monitoring/internal/aggregator"
	"system-monitoring/internal/collector"
	"system-monitoring/proto"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// StatsServer реализует gRPC сервис статистики
type StatsServer struct {
	proto.UnimplementedStatsServiceServer
	statsChan chan *collector.Stats
	mu        sync.RWMutex
	clients   map[string]*clientAggregator
}

// clientAggregator хранит агрегатор для клиента
type clientAggregator struct {
	agg      *aggregator.Aggregator
	statsSub chan *collector.Stats
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewStatsServer создает новый сервер статистики
func NewStatsServer(statsChan chan *collector.Stats) *StatsServer {
	return &StatsServer{
		statsChan: statsChan,
		clients:   make(map[string]*clientAggregator),
	}
}

// Start запускает сервер (распределяет статистику клиентам)
func (s *StatsServer) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case stats := <-s.statsChan:
			s.mu.RLock()
			for _, client := range s.clients {
				select {
				case client.statsSub <- stats:
				default:
					// Пропуск, если канал переполнен
				}
			}
			s.mu.RUnlock()
		}
	}
}

// GetStats реализует server-side streaming RPC
func (s *StatsServer) GetStats(req *proto.StatsRequest, stream proto.StatsService_GetStatsServer) error {
	if req.IntervalSeconds <= 0 || req.WindowSeconds <= 0 {
		return status.Error(codes.InvalidArgument, "interval_seconds and window_seconds must be positive")
	}

	if req.WindowSeconds < req.IntervalSeconds {
		return status.Error(codes.InvalidArgument, "window_seconds must be >= interval_seconds")
	}

	// Создание нового агрегатора для этого клиента
	enabled := map[string]bool{
		"load_average": true,
		"cpu":          true,
		"disk":         true,
		"network":      true,
	}

	clientAgg := aggregator.NewAggregator(int(req.WindowSeconds), enabled)
	clientCtx, cancel := context.WithCancel(stream.Context())
	clientID := fmt.Sprintf("%p", stream) // Уникальный ID клиента

	client := &clientAggregator{
		agg:      clientAgg,
		statsSub: make(chan *collector.Stats, 100),
		ctx:      clientCtx,
		cancel:   cancel,
	}

	// Регистрация клиента
	s.mu.Lock()
	s.clients[clientID] = client
	s.mu.Unlock()

	// Удаление клиента при выходе
	defer func() {
		s.mu.Lock()
		delete(s.clients, clientID)
		s.mu.Unlock()
		cancel()
	}()

	// Запуск горутины для получения статистики
	go func() {
		for {
			select {
			case <-clientCtx.Done():
				return
			case stats := <-client.statsSub:
				clientAgg.Add(stats)
			}
		}
	}()

	interval := time.Duration(req.IntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Ожидание накопления окна данных
	windowDuration := time.Duration(req.WindowSeconds) * time.Second
	time.Sleep(windowDuration)

	for {
		select {
		case <-clientCtx.Done():
			return clientCtx.Err()
		case <-ticker.C:
			avgStats := clientAgg.GetAverage()
			if avgStats == nil {
				continue
			}

			response := s.convertToProto(avgStats)
			if err := stream.Send(response); err != nil {
				return fmt.Errorf("failed to send stats: %w", err)
			}
		}
	}
}

// convertToProto конвертирует внутреннюю статистику в protobuf формат
func (s *StatsServer) convertToProto(stats *collector.Stats) *proto.StatsResponse {
	if stats == nil {
		return &proto.StatsResponse{Timestamp: time.Now().Unix()}
	}

	response := &proto.StatsResponse{
		Timestamp: stats.Timestamp.Unix(),
	}

	if stats.LoadAverage != nil {
		response.LoadAvg = &proto.LoadAverage{
			Load1:  stats.LoadAverage.Load1,
			Load5:  stats.LoadAverage.Load5,
			Load15: stats.LoadAverage.Load15,
		}
	}

	if stats.CPU != nil {
		response.Cpu = &proto.CPUStats{
			UserPercent:   stats.CPU.UserPercent,
			SystemPercent: stats.CPU.SystemPercent,
			IdlePercent:   stats.CPU.IdlePercent,
		}
	}

	if stats.Disk != nil {
		diskStats := &proto.DiskStats{}

		if stats.Disk.IO != nil {
			diskStats.Io = &proto.DiskIO{
				Tps:      stats.Disk.IO.TPS,
				KbPerSec: stats.Disk.IO.KBPerSec,
			}
		}

		diskStats.Filesystems = make([]*proto.Filesystem, 0, len(stats.Disk.Filesystems))
		for _, fs := range stats.Disk.Filesystems {
			diskStats.Filesystems = append(diskStats.Filesystems, &proto.Filesystem{
				MountPoint:        fs.MountPoint,
				UsedMb:            fs.UsedMB,
				UsedPercent:       fs.UsedPercent,
				UsedInodes:        fs.UsedInodes,
				UsedInodesPercent: fs.UsedInodesPercent,
			})
		}

		response.Disk = diskStats
	}

	if stats.Network != nil {
		netStats := &proto.NetworkStats{}

		netStats.Protocols = make([]*proto.ProtocolStats, 0, len(stats.Network.Protocols))
		for _, p := range stats.Network.Protocols {
			netStats.Protocols = append(netStats.Protocols, &proto.ProtocolStats{
				Protocol: p.Protocol,
				Bytes:    p.Bytes,
				Percent:  p.Percent,
			})
		}

		netStats.Traffic = make([]*proto.TrafficStats, 0, len(stats.Network.Traffic))
		for _, t := range stats.Network.Traffic {
			netStats.Traffic = append(netStats.Traffic, &proto.TrafficStats{
				Source:      t.Source,
				Destination: t.Destination,
				Protocol:    t.Protocol,
				BytesPerSec: t.BytesPerSec,
			})
		}

		netStats.Listening = make([]*proto.ListeningSocket, 0, len(stats.Network.Listening))
		for _, l := range stats.Network.Listening {
			netStats.Listening = append(netStats.Listening, &proto.ListeningSocket{
				Command:  l.Command,
				Pid:      l.PID,
				User:     l.User,
				Protocol: l.Protocol,
				Port:     l.Port,
			})
		}

		if stats.Network.TCPConnections != nil {
			netStats.TcpConnections = &proto.TCPConnections{
				Established: stats.Network.TCPConnections.Established,
				FinWait:     stats.Network.TCPConnections.FinWait,
				SynRecv:     stats.Network.TCPConnections.SynRecv,
				TimeWait:    stats.Network.TCPConnections.TimeWait,
				CloseWait:   stats.Network.TCPConnections.CloseWait,
				Other:       stats.Network.TCPConnections.Other,
			}
		}

		response.Network = netStats
	}

	return response
}

// RegisterService регистрирует сервис в gRPC сервере
func (s *StatsServer) RegisterService(grpcServer *grpc.Server) {
	proto.RegisterStatsServiceServer(grpcServer, s)
}
