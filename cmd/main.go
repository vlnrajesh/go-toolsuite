package main

import (
	"flag"
	"fmt"
	"go-toolsuite/internal/server"
	"go-toolsuite/internal/syswatch"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run main.go serve [--port 8080]")
		fmt.Println("  go run main.go syswatch")
		return
	}

	command := os.Args[1]

	switch command {
	case "serve":
		port := flag.Int("port", 8080, "Port for the server")
		flag.CommandLine.Parse(os.Args[2:])
		server.StartServer(*port)

	case "syswatch":
		stats, err := syswatch.GetSystemStats()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("🖥️ System Health @ %s\n", stats.Timestamp)
		fmt.Printf("CPU Usage: %.2f%%\n", stats.CPUUsage)
		fmt.Printf("Memory: %.2f / %.2f MB\n", stats.MemoryUsage, stats.MemoryTotalMB)
		fmt.Printf("Disk Usage: %.2f%%\n", stats.DiskUsagePercent)

	default:
		fmt.Println("Unknown command. Use 'serve' or 'syswatch'.")
	}
}
