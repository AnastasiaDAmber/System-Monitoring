package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
	"system-monitoring/proto"
	"text/tabwriter"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

//nolint:gocyclo // Основная логика клиента с обработкой разных типов статистики
func main() {
	var (
		address     = flag.String("address", "localhost:50051", "gRPC server address")
		interval    = flag.Int("interval", 5, "Interval in seconds (N)")
		window      = flag.Int("window", 15, "Window in seconds (M)")
		showNetwork = flag.Bool("network", true, "Show network statistics")
	)
	flag.Parse()

	// Покдлючение к серверу
	conn, err := grpc.Dial(*address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	client := proto.NewStatsServiceClient(conn)

	// Создание запроса
	req := &proto.StatsRequest{
		IntervalSeconds: int32(*interval),
		WindowSeconds:   int32(*window),
	}

	// Получение потока статистики
	ctx, cancel := context.WithCancel(context.Background())

	stream, err := client.GetStats(ctx, req)
	if err != nil {
		cancel()
		conn.Close()
		log.Fatalf("Failed to get stats: %v", err)
	}
	defer cancel()
	defer conn.Close()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		cancel()
	}()

	// Вывод статистики
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	defer w.Flush()

	fmt.Fprintf(w, "System Monitoring Client\n")
	fmt.Fprintf(w, "Interval: %ds, Window: %ds\n\n", *interval, *window)

	for {
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error receiving stats: %v", err)
			break
		}

		// Очистка экрана
		fmt.Print("\033[2J\033[H")

		fmt.Fprintf(w, "=== System Statistics ===\n")
		fmt.Fprintf(w, "Timestamp: %s\n\n", time.Unix(response.Timestamp, 0).Format(time.RFC3339))

		// Load Average
		if response.LoadAvg != nil {
			fmt.Fprintf(w, "--- Load Average ---\n")
			fmt.Fprintf(w, "Load 1min:\t%.2f\n", response.LoadAvg.Load1)
			fmt.Fprintf(w, "Load 5min:\t%.2f\n", response.LoadAvg.Load5)
			fmt.Fprintf(w, "Load 15min:\t%.2f\n\n", response.LoadAvg.Load15)
		}

		// CPU
		if response.Cpu != nil {
			fmt.Fprintf(w, "--- CPU Statistics ---\n")
			fmt.Fprintf(w, "User:\t%.2f%%\n", response.Cpu.UserPercent)
			fmt.Fprintf(w, "System:\t%.2f%%\n", response.Cpu.SystemPercent)
			fmt.Fprintf(w, "Idle:\t%.2f%%\n\n", response.Cpu.IdlePercent)
		}

		// Disk
		if response.Disk != nil {
			fmt.Fprintf(w, "--- Disk Statistics ---\n")
			if response.Disk.Io != nil {
				fmt.Fprintf(w, "TPS:\t%.2f\n", response.Disk.Io.Tps)
				fmt.Fprintf(w, "KB/s:\t%.2f\n\n", response.Disk.Io.KbPerSec)
			}

			if len(response.Disk.Filesystems) > 0 {
				fmt.Fprintf(w, "Filesystems:\n")
				fmt.Fprintf(w, "Mount Point\tUsed MB\tUsed %%\tUsed Inodes\tInodes %%\n")
				for _, fs := range response.Disk.Filesystems {
					fmt.Fprintf(w, "%s\t%d\t%.2f%%\t%d\t%.2f%%\n",
						fs.MountPoint, fs.UsedMb, fs.UsedPercent,
						fs.UsedInodes, fs.UsedInodesPercent)
				}
				fmt.Fprintf(w, "\n")
			}
		}

		// Network
		if *showNetwork && response.Network != nil {
			fmt.Fprintf(w, "--- Network Statistics ---\n")

			// Protocols
			if len(response.Network.Protocols) > 0 {
				fmt.Fprintf(w, "Top Protocols:\n")
				fmt.Fprintf(w, "Protocol\tBytes\tPercent\n")
				for _, p := range response.Network.Protocols {
					fmt.Fprintf(w, "%s\t%d\t%.2f%%\n", p.Protocol, p.Bytes, p.Percent)
				}
				fmt.Fprintf(w, "\n")
			}

			// Traffic
			if len(response.Network.Traffic) > 0 {
				fmt.Fprintf(w, "Top Traffic:\n")
				fmt.Fprintf(w, "Source\tDestination\tProtocol\tB/s\n")
				for _, t := range response.Network.Traffic {
					fmt.Fprintf(w, "%s\t%s\t%s\t%.2f\n",
						t.Source, t.Destination, t.Protocol, t.BytesPerSec)
				}
				fmt.Fprintf(w, "\n")
			}

			// Listening sockets
			if len(response.Network.Listening) > 0 {
				fmt.Fprintf(w, "Listening Sockets:\n")
				fmt.Fprintf(w, "Command\tPID\tUser\tProtocol\tPort\n")
				for _, l := range response.Network.Listening {
					fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%d\n",
						l.Command, l.Pid, l.User, l.Protocol, l.Port)
				}
				fmt.Fprintf(w, "\n")
			}

			// TCP Connections
			if response.Network.TcpConnections != nil {
				fmt.Fprintf(w, "TCP Connections:\n")
				fmt.Fprintf(w, "ESTABLISHED:\t%d\n", response.Network.TcpConnections.Established)
				fmt.Fprintf(w, "FIN_WAIT:\t%d\n", response.Network.TcpConnections.FinWait)
				fmt.Fprintf(w, "SYN_RECV:\t%d\n", response.Network.TcpConnections.SynRecv)
				fmt.Fprintf(w, "TIME_WAIT:\t%d\n", response.Network.TcpConnections.TimeWait)
				fmt.Fprintf(w, "CLOSE_WAIT:\t%d\n", response.Network.TcpConnections.CloseWait)
				fmt.Fprintf(w, "OTHER:\t%d\n\n", response.Network.TcpConnections.Other)
			}
		}

		w.Flush()
		time.Sleep(100 * time.Millisecond)
	}
}
