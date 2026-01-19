package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"system-monitoring/internal/collector"
	"system-monitoring/internal/config"
	"system-monitoring/internal/manager"
	"system-monitoring/internal/server"
	"time"

	"google.golang.org/grpc"
)

func main() {
	var (
		port       = flag.Int("port", 50051, "gRPC server port")
		configPath = flag.String("config", "", "Path to configuration file")
	)
	flag.Parse()

	// Загрузка конфигурации
	cfg := config.DefaultConfig()
	if *configPath != "" {
		loadedCfg, err := config.LoadFromFile(*configPath)
		if err != nil {
			log.Printf("Warning: failed to load config from %s: %v, using defaults", *configPath, err)
		} else {
			cfg = loadedCfg
		}
	}

	// Переопределение порта из аргументов командной строки
	if *port != 50051 {
		cfg.Port = *port
	}

	// Создание канала для статистики
	statsChan := make(chan *collector.Stats, 100)

	// Создание менеджера
	mgr := manager.NewManager(cfg, statsChan)

	// Создание gRPC сервера
	grpcServer := grpc.NewServer()
	statsServer := server.NewStatsServer(statsChan)
	statsServer.RegisterService(grpcServer)

	// Запуск менеджера (сбор статистики каждую секунду)
	mgr.Start(1 * time.Second)

	// Запуск сервера распределения статистики
	ctx, cancel := context.WithCancel(context.Background())
	go statsServer.Start(ctx)

	// Запуск gRPC сервера
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		cancel()
		mgr.Stop()
		log.Fatalf("Failed to listen: %v", err)
	}
	defer cancel()

	log.Printf("Starting gRPC server on port %d", cfg.Port)
	log.Printf("Enabled collectors: LoadAverage=%v, CPU=%v, Disk=%v, Network=%v",
		cfg.Enabled.LoadAverage, cfg.Enabled.CPU, cfg.Enabled.Disk, cfg.Enabled.Network)

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-sigChan
	log.Println("Shutting down...")

	// Остановка сервера
	grpcServer.GracefulStop()

	// Остановка менеджера
	mgr.Stop()

	log.Println("Server stopped")
}
