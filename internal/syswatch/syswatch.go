package syswatch

import (
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"time"
)

type SystemStats struct {
	CPUUsage         float64
	MemoryUsage      float64
	MemoryTotalMB    float64
	DiskUsagePercent float64
	Timestamp        string
}

func GetSystemStats() (*SystemStats, error) {
	cpuUsage, err := cpu.Percent(time.Second, false)
	if err != nil {
		return nil, err
	}
	vmstats, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	diskstat, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}
	stats := &SystemStats{
		CPUUsage:         cpuUsage[0],
		MemoryUsage:      float64(vmstats.Used) / (1024 * 1024),
		MemoryTotalMB:    float64(vmstats.Total) / (1024 * 1024),
		DiskUsagePercent: diskstat.UsedPercent,
		Timestamp:        time.Now().Format(time.RFC3339),
	}
	return stats, nil
}
