package services

// import (
// 	"bufio"
// 	"context"
// 	"fmt"
// 	"os"
// 	"runtime"
// 	"sort"
// 	"strings"
// 	"sync"
// 	"sync/atomic"
// 	"time"

// 	json "github.com/goccy/go-json"
// 	"github.com/gofiber/fiber/v3"
// 	"github.com/shirou/gopsutil/v4/cpu"
// 	"github.com/shirou/gopsutil/v4/disk"
// 	"github.com/shirou/gopsutil/v4/host"
// 	"github.com/shirou/gopsutil/v4/load"
// 	"github.com/shirou/gopsutil/v4/mem"
// 	gonet "github.com/shirou/gopsutil/v4/net"
// 	"github.com/shirou/gopsutil/v4/process"
// )

// type Collection struct {
// 	Partial bool     `json:"partial"`
// 	Errors  []string `json:"errors"`
// }

// type MetricError struct {
// 	Errors []string
// 	mu     sync.Mutex
// }

// func (e *MetricError) Add(name string, err error) {
// 	if err == nil {
// 		return
// 	}
// 	e.mu.Lock()
// 	defer e.mu.Unlock()
// 	e.Errors = append(e.Errors, name+": "+err.Error())
// }

// type CPUStats struct {
// 	UsagePercent float64   `json:"usage_percent"`
// 	Cores        int       `json:"cores"`
// 	PerCore      []float64 `json:"per_core"`
// }

// type MemoryStats struct {
// 	UsedBytes      uint64  `json:"used_bytes"`
// 	TotalBytes     uint64  `json:"total_bytes"`
// 	AvailableBytes uint64  `json:"available_bytes"`
// 	UsedPercent    float64 `json:"used_percent"`
// }

// type SwapStats struct {
// 	UsedBytes   uint64  `json:"used_bytes"`
// 	TotalBytes  uint64  `json:"total_bytes"`
// 	UsedPercent float64 `json:"used_percent"`
// }

// type DiskStats struct {
// 	Device      string  `json:"device"`
// 	Mountpoint  string  `json:"mountpoint"`
// 	Fstype      string  `json:"fstype"`
// 	UsedBytes   uint64  `json:"used_bytes"`
// 	TotalBytes  uint64  `json:"total_bytes"`
// 	FreeBytes   uint64  `json:"free_bytes"`
// 	UsedPercent float64 `json:"used_percent"`
// }

// type NetworkStats struct {
// 	Interface  string  `json:"interface"`
// 	BytesRecv  uint64  `json:"bytes_recv"`
// 	BytesSent  uint64  `json:"bytes_sent"`
// 	ReceiveBPS float64 `json:"receive_bps"`
// 	SendBPS    float64 `json:"send_bps"`
// }

// type LoadStats struct {
// 	Load1  float64 `json:"load1"`
// 	Load5  float64 `json:"load5"`
// 	Load15 float64 `json:"load15"`
// }

// type ProcessStats struct {
// 	PID        int32   `json:"pid"`
// 	Name       string  `json:"name"`
// 	Username   string  `json:"username"`
// 	RSSBytes   uint64  `json:"rss_bytes"`
// 	Threads    int32   `json:"threads"`
// 	CPUPercent float64 `json:"cpu_percent"`
// }

// type VPSMetrics struct {
// 	Hostname        string         `json:"hostname"`
// 	OS              string         `json:"os"`
// 	Platform        string         `json:"platform"`
// 	PlatformVersion string         `json:"platform_version"`
// 	UptimeSeconds   uint64         `json:"uptime_seconds"`
// 	CPU             CPUStats       `json:"cpu"`
// 	Memory          MemoryStats    `json:"memory"`
// 	Swap            SwapStats      `json:"swap"`
// 	Disk            []DiskStats    `json:"disk"`
// 	Network         []NetworkStats `json:"network"`
// 	LoadAverage     LoadStats      `json:"load_average"`
// 	ProcessTotal    int            `json:"process_total"`
// 	Processes       []ProcessStats `json:"processes"`
// 	TCPConnections  int            `json:"tcp_connections"`
// }

// type Response struct {
// 	CollectedAt string     `json:"collected_at"`
// 	Collection  Collection `json:"collection"`
// 	System      VPSMetrics `json:"system"`
// 	OS          OSStats    `json:"os"`
// }

// type OSStats struct {
// 	CPU      float64 `json:"cpu"`
// 	RAM      uint64  `json:"ram"`
// 	TotalRAM uint64  `json:"total_ram"`
// 	LoadAvg  float64 `json:"load_avg"`
// 	Conns    int     `json:"conns"`
// }

// type Monitor struct {
// 	mu          sync.RWMutex
// 	latest      Response
// 	ready       bool
// 	previousNet map[string]gonet.IOCountersStat
// 	previousAt  time.Time
// }

// var (
// 	monitor *Monitor
// 	once    sync.Once
// )

// func InitMonitor() {
// 	once.Do(func() {
// 		monitor = NewMonitor()
// 		go monitor.Start(context.Background(), 2*time.Second)
// 	})
// }

// func GetMonitor() *Monitor {
// 	return monitor
// }

// func NewMonitor() *Monitor {
// 	return &Monitor{}
// }

// func (m *Monitor) Collect(ctx context.Context) Response {
// 	errs := &MetricError{}

// 	result := VPSMetrics{
// 		Disk:      []DiskStats{},
// 		Network:   []NetworkStats{},
// 		Processes: []ProcessStats{},
// 	}

// 	// Host information
// 	info, err := host.InfoWithContext(ctx)
// 	errs.Add("host", err)

// 	if err == nil {
// 		result.Hostname = info.Hostname
// 		result.OS = info.OS
// 		result.Platform = info.Platform
// 		result.PlatformVersion = info.PlatformVersion
// 		result.UptimeSeconds = info.Uptime
// 	}

// 	// CPU
// 	cpuUsage, err := cpu.PercentWithContext(ctx, 0, false)
// 	errs.Add("cpu", err)

// 	if err == nil && len(cpuUsage) > 0 {
// 		result.CPU.UsagePercent = cpuUsage[0]
// 	}

// 	perCore, err := cpu.PercentWithContext(ctx, 0, true)
// 	errs.Add("cpu_per_core", err)

// 	if err == nil {
// 		result.CPU.PerCore = perCore
// 	}

// 	count, err := cpu.CountsWithContext(ctx, true)
// 	errs.Add("cpu_count", err)
// 	if err == nil {
// 		result.CPU.Cores = count
// 	}

// 	// Memory
// 	vm, err := mem.VirtualMemoryWithContext(ctx)
// 	errs.Add("memory", err)

// 	if err == nil {
// 		result.Memory = MemoryStats{
// 			UsedBytes:      vm.Used,
// 			TotalBytes:     vm.Total,
// 			AvailableBytes: vm.Available,
// 			UsedPercent:    vm.UsedPercent,
// 		}
// 	}

// 	// Swap
// 	sw, err := mem.SwapMemoryWithContext(ctx)
// 	errs.Add("swap", err)

// 	if err == nil {
// 		result.Swap = SwapStats{
// 			UsedBytes:   sw.Used,
// 			TotalBytes:  sw.Total,
// 			UsedPercent: sw.UsedPercent,
// 		}
// 	}

// 	// Disk
// 	partitions, err := disk.PartitionsWithContext(ctx, false)
// 	errs.Add("disk_partitions", err)

// 	for _, partition := range partitions {
// 		usage, err := disk.UsageWithContext(ctx, partition.Mountpoint)
// 		if err != nil {
// 			errs.Add("disk:"+partition.Mountpoint, err)
// 			continue
// 		}

// 		result.Disk = append(result.Disk, DiskStats{
// 			Device:      partition.Device,
// 			Mountpoint:  partition.Mountpoint,
// 			Fstype:      partition.Fstype,
// 			UsedBytes:   usage.Used,
// 			TotalBytes:  usage.Total,
// 			FreeBytes:   usage.Free,
// 			UsedPercent: usage.UsedPercent,
// 		})
// 	}

// 	// Network interfaces
// 	netCounters, err := gonet.IOCountersWithContext(ctx, true)
// 	errs.Add("network", err)

// 	for _, n := range netCounters {
// 		result.Network = append(result.Network, NetworkStats{
// 			Interface: n.Name,
// 			BytesRecv: n.BytesRecv,
// 			BytesSent: n.BytesSent,
// 		})
// 	}

// 	// Load average
// 	avg, err := load.AvgWithContext(ctx)
// 	errs.Add("load", err)

// 	if err == nil {
// 		result.LoadAverage = LoadStats{
// 			Load1:  avg.Load1,
// 			Load5:  avg.Load5,
// 			Load15: avg.Load15,
// 		}
// 	}

// 	// Processes
// 	processes, err := process.ProcessesWithContext(ctx)
// 	errs.Add("processes", err)

// 	if err == nil {
// 		result.ProcessTotal = len(processes)

// 		for _, p := range processes {
// 			name, err := p.NameWithContext(ctx)
// 			if err != nil {
// 				continue
// 			}

// 			username, _ := p.UsernameWithContext(ctx)
// 			memory, _ := p.MemoryInfoWithContext(ctx)
// 			threads, _ := p.NumThreadsWithContext(ctx)
// 			cpuPercent, _ := p.CPUPercentWithContext(ctx)

// 			item := ProcessStats{
// 				PID:        p.Pid,
// 				Name:       name,
// 				Username:   username,
// 				Threads:    threads,
// 				CPUPercent: cpuPercent,
// 			}

// 			if memory != nil {
// 				item.RSSBytes = memory.RSS
// 			}

// 			result.Processes = append(result.Processes, item)
// 		}

// 		// Largest processes by resident memory
// 		sort.Slice(result.Processes, func(i, j int) bool {
// 			return result.Processes[i].RSSBytes >
// 				result.Processes[j].RSSBytes
// 		})

// 		if len(result.Processes) > 50 {
// 			result.Processes = result.Processes[:50]
// 		}
// 	}

// 	// TCP connections
// 	connections, err := gonet.ConnectionsWithContext(ctx, "tcp")
// 	errs.Add("tcp_connections", err)

// 	if err == nil {
// 		result.TCPConnections = len(connections)
// 	}

// 	response := Response{
// 		CollectedAt: time.Now().UTC().Format(time.RFC3339Nano),
// 		Collection: Collection{
// 			Partial: len(errs.Errors) > 0,
// 			Errors:  errs.Errors,
// 		},
// 		System: result,
// 		OS: OSStats{
// 			CPU:      result.CPU.UsagePercent,
// 			RAM:      result.Memory.UsedBytes,
// 			TotalRAM: result.Memory.TotalBytes,
// 			LoadAvg:  result.LoadAverage.Load1,
// 			Conns:    result.TCPConnections,
// 		},
// 	}

// 	return response
// }

// Background collector
// func (m *Monitor) Start(ctx context.Context, interval time.Duration) {
// 	// Establish CPU sampling baseline
// 	_, _ = cpu.PercentWithContext(ctx, 0, false)
// 	_, _ = cpu.PercentWithContext(ctx, 0, true)

// 	ticker := time.NewTicker(interval)
// 	defer ticker.Stop()

// 	// Collect immediately
// 	m.update(ctx)

// 	for {
// 		select {
// 		case <-ctx.Done():
// 			return
// 		case <-ticker.C:
// 			m.update(ctx)
// 		}
// 	}
// }

// func (m *Monitor) update(ctx context.Context) {
// 	response := m.Collect(ctx)

// 	m.mu.Lock()
// 	defer m.mu.Unlock()

// 	now := time.Now()

// 	if m.previousNet == nil {
// 		m.previousNet = make(map[string]gonet.IOCountersStat)
// 	}

// 	if !m.previousAt.IsZero() {
// 		elapsed := now.Sub(m.previousAt).Seconds()

// 		if elapsed > 0 {
// 			for i := range response.System.Network {
// 				current := response.System.Network[i]

// 				previous, exists := m.previousNet[current.Interface]
// 				if !exists {
// 					continue
// 				}

// 				currentCounter := gonet.IOCountersStat{
// 					BytesRecv: current.BytesRecv,
// 					BytesSent: current.BytesSent,
// 				}

// 				if currentCounter.BytesRecv >= previous.BytesRecv {
// 					response.System.Network[i].ReceiveBPS =
// 						float64(currentCounter.BytesRecv-previous.BytesRecv) *
// 							8 / elapsed
// 				}

// 				if currentCounter.BytesSent >= previous.BytesSent {
// 					response.System.Network[i].SendBPS =
// 						float64(currentCounter.BytesSent-previous.BytesSent) *
// 							8 / elapsed
// 				}
// 			}
// 		}
// 	}

// 	for _, n := range response.System.Network {
// 		m.previousNet[n.Interface] = gonet.IOCountersStat{
// 			BytesRecv: n.BytesRecv,
// 			BytesSent: n.BytesSent,
// 		}
// 	}

// 	m.previousAt = now
// 	m.latest = response
// 	m.ready = true
// }

// func (m *Monitor) Get() (Response, bool) {
// 	m.mu.RLock()
// 	defer m.mu.RUnlock()

// 	return m.latest, m.ready
// }

// func MonitorService(c fiber.Ctx) error {
// 	m := GetMonitor()

// 	if m == nil {
// 		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "monitor service not initialized",
// 		})
// 	}

// 	response, ready := m.Get()

// 	if !ready {
// 		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "VPS metrics are initializing",
// 		})
// 	}

// 	// Normal JSON response
// 	if c.Query("stream") != "true" {
// 		return c.Status(fiber.StatusOK).JSON(response)
// 	}

// 	// SSE headers
// 	c.Set("Content-Type", "text/event-stream")
// 	c.Set("Cache-Control", "no-cache")
// 	c.Set("Connection", "keep-alive")
// 	c.Set("X-Accel-Buffering", "no")

// 	return c.SendStreamWriter(func(w *bufio.Writer) {
// 		ticker := time.NewTicker(2 * time.Second)
// 		defer ticker.Stop()

// 		for {
// 			metrics, ready := m.Get()

// 			if ready {
// 				data, err := json.Marshal(metrics)
// 				if err != nil {
// 					return
// 				}

// 				if _, err := fmt.Fprintf(w, "event: metrics\ndata: %s\n\n", data); err != nil {
// 					return
// 				}
// 			} else {
// 				if _, err := fmt.Fprint(w, ": waiting for metrics\n\n"); err != nil {
// 					return
// 				}
// 			}

// 			// Detect disconnected clients
// 			if err := w.Flush(); err != nil {
// 				return
// 			}

// 			<-ticker.C
// 		}
// 	})
// }
