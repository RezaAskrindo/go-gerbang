package services

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gonet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// Public JSON structures are intentionally kept compatible with the existing API.
type Collection struct {
	Partial bool     `json:"partial"`
	Errors  []string `json:"errors"`
}

type MetricError struct {
	Errors []string
	mu     sync.Mutex
}

func (e *MetricError) Add(name string, err error) {
	if e == nil || err == nil {
		return
	}
	e.mu.Lock()
	e.Errors = append(e.Errors, name+": "+err.Error())
	e.mu.Unlock()
}

type CPUStats struct {
	UsagePercent float64   `json:"usage_percent"`
	Cores        int       `json:"cores"`
	PerCore      []float64 `json:"per_core"`
}

type MemoryStats struct {
	UsedBytes      uint64  `json:"used_bytes"`
	TotalBytes     uint64  `json:"total_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsedPercent    float64 `json:"used_percent"`
}

type SwapStats struct {
	UsedBytes   uint64  `json:"used_bytes"`
	TotalBytes  uint64  `json:"total_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type DiskStats struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	UsedBytes   uint64  `json:"used_bytes"`
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type NetworkStats struct {
	Interface  string  `json:"interface"`
	BytesRecv  uint64  `json:"bytes_recv"`
	BytesSent  uint64  `json:"bytes_sent"`
	ReceiveBPS float64 `json:"receive_bps"`
	SendBPS    float64 `json:"send_bps"`
}

type LoadStats struct {
	Load1  float64 `json:"load1"`
	Load5  float64 `json:"load5"`
	Load15 float64 `json:"load15"`
}

type ProcessStats struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	Username   string  `json:"username"`
	RSSBytes   uint64  `json:"rss_bytes"`
	Threads    int32   `json:"threads"`
	CPUPercent float64 `json:"cpu_percent"`
}

type VPSMetrics struct {
	Hostname        string         `json:"hostname"`
	OS              string         `json:"os"`
	Platform        string         `json:"platform"`
	PlatformVersion string         `json:"platform_version"`
	UptimeSeconds   uint64         `json:"uptime_seconds"`
	CPU             CPUStats       `json:"cpu"`
	Memory          MemoryStats    `json:"memory"`
	Swap            SwapStats      `json:"swap"`
	Disk            []DiskStats    `json:"disk"`
	Network         []NetworkStats `json:"network"`
	LoadAverage     LoadStats      `json:"load_average"`
	ProcessTotal    int            `json:"process_total"`
	Processes       []ProcessStats `json:"processes"`
	TCPConnections  int            `json:"tcp_connections"`
}

type Response struct {
	CollectedAt string     `json:"collected_at"`
	Collection  Collection `json:"collection"`
	System      VPSMetrics `json:"system"`
	OS          OSStats    `json:"os"`
}

type OSStats struct {
	CPU      float64 `json:"cpu"`
	RAM      uint64  `json:"ram"`
	TotalRAM uint64  `json:"total_ram"`
	LoadAvg  float64 `json:"load_avg"`
	Conns    int     `json:"conns"`
}

const (
	fastEvery    = 2 * time.Second
	diskEvery    = 30 * time.Second
	partsEvery   = 10 * time.Minute
	connsEvery   = 30 * time.Second
	activeWindow = 60 * time.Second
	topProcs     = 50
	detailProcs  = 10
)

type staticInfo struct {
	Hostname, OS, Platform, PlatformVersion string
	BootTime                                uint64
	Cores                                   int
}

type netPrev struct {
	recv uint64
	sent uint64
}

type processCPUSample struct {
	createdAt    int64
	totalSeconds float64
	sampledAt    time.Time
}

type slowCache struct {
	partsAt       time.Time
	disksAt       time.Time
	connsAt       time.Time
	procsAt       time.Time // last successful process collection
	procAttemptAt time.Time // last process collection attempt

	parts     []disk.PartitionStat
	disks     []DiskStats
	conns     int
	procs     []ProcessStats
	procTotal int
}

type processCandidate struct {
	stat ProcessStats
	proc *process.Process
}

type Monitor struct {
	// collectMu serializes Collect calls because the caches below are mutable.
	collectMu sync.Mutex
	startOnce sync.Once

	static   staticInfo
	staticOK bool
	prevNet  map[string]netPrev
	prevAt   time.Time
	slow     slowCache

	// CPU samples are keyed by PID and retain the timestamp of the last successful
	// sample for that PID. This avoids dividing by the most recent global attempt
	// interval when a process temporarily falls outside the Top 50.
	procCPUSamples map[int32]processCPUSample

	lastSeen atomic.Int64

	mu         sync.Mutex
	latest     Response
	payload    []byte
	payloadSeq uint64
	seq        uint64
	ready      bool
}

var (
	monitor *Monitor
	once    sync.Once
)

// InitMonitor preserves the original initialization entry point.
func InitMonitor() {
	_ = GetMonitor()
}

// GetMonitor lazily initializes the singleton and synchronizes concurrent callers.
func GetMonitor() *Monitor {
	once.Do(func() {
		monitor = NewMonitor()
		go monitor.Start(context.Background(), fastEvery)
	})
	return monitor
}

func NewMonitor() *Monitor {
	return &Monitor{
		prevNet:        make(map[string]netPrev),
		procCPUSamples: make(map[int32]processCPUSample),
		slow: slowCache{
			parts: make([]disk.PartitionStat, 0),
			disks: make([]DiskStats, 0),
			procs: make([]ProcessStats, 0),
		},
	}
}

func (m *Monitor) touch() {
	m.lastSeen.Store(time.Now().UnixNano())
}

func (m *Monitor) active(now time.Time) bool {
	last := m.lastSeen.Load()
	return last > 0 && now.UnixNano()-last < int64(activeWindow)
}

func processCollectionInterval() time.Duration {
	switch runtime.GOOS {
	case "windows":
		return 180 * time.Second
	case "darwin":
		return 90 * time.Second
	default: // Linux
		return 60 * time.Second
	}
}

// Collect creates a new snapshot. It is serialized to protect internal caches,
// including when callers invoke Collect directly instead of using Start only.
func (m *Monitor) Collect(ctx context.Context) Response {
	if ctx == nil {
		ctx = context.Background()
	}

	m.collectMu.Lock()
	defer m.collectMu.Unlock()

	errs := &MetricError{}
	now := time.Now()

	if !m.staticOK {
		m.loadStatic(ctx, errs)
	}

	res := VPSMetrics{
		Hostname:        m.static.Hostname,
		OS:              m.static.OS,
		Platform:        m.static.Platform,
		PlatformVersion: m.static.PlatformVersion,
		Disk:            make([]DiskStats, 0),
		Network:         make([]NetworkStats, 0),
		Processes:       make([]ProcessStats, 0),
	}
	res.CPU.Cores = m.static.Cores

	if m.static.BootTime > 0 && uint64(now.Unix()) > m.static.BootTime {
		res.UptimeSeconds = uint64(now.Unix()) - m.static.BootTime
	}

	// Fast tier: CPU, memory/swap, and network counters.
	if perCore, err := cpu.PercentWithContext(ctx, 0, true); err != nil {
		errs.Add("cpu", err)
	} else if len(perCore) > 0 {
		sum := 0.0
		for _, value := range perCore {
			sum += value
		}
		res.CPU.PerCore = perCore
		res.CPU.UsagePercent = sum / float64(len(perCore))
		if res.CPU.Cores == 0 {
			res.CPU.Cores = len(perCore)
		}
	}

	if vm, err := mem.VirtualMemoryWithContext(ctx); err != nil {
		errs.Add("memory", err)
	} else {
		res.Memory = MemoryStats{
			UsedBytes:      vm.Used,
			TotalBytes:     vm.Total,
			AvailableBytes: vm.Available,
			UsedPercent:    vm.UsedPercent,
		}

		swapTotal, swapFree := vm.SwapTotal, vm.SwapFree
		if swapTotal == 0 && runtime.GOOS != "linux" {
			if swap, err := mem.SwapMemoryWithContext(ctx); err != nil {
				errs.Add("swap", err)
			} else {
				swapTotal, swapFree = swap.Total, swap.Free
			}
		}

		var swapUsed uint64
		if swapTotal > swapFree {
			swapUsed = swapTotal - swapFree
		}
		var swapPercent float64
		if swapTotal > 0 {
			swapPercent = float64(swapUsed) / float64(swapTotal) * 100
		}
		res.Swap = SwapStats{
			UsedBytes:   swapUsed,
			TotalBytes:  swapTotal,
			UsedPercent: swapPercent,
		}
	}

	// gopsutil's load.Avg is supported on Linux, but not on Windows or Darwin.
	// Keep the JSON fields present and zero-valued on those platforms.
	if runtime.GOOS == "linux" {
		if avg, err := load.AvgWithContext(ctx); err != nil {
			errs.Add("load", err)
		} else {
			res.LoadAverage = LoadStats{
				Load1:  avg.Load1,
				Load5:  avg.Load5,
				Load15: avg.Load15,
			}
		}
	}

	if counters, err := gonet.IOCountersWithContext(ctx, true); err != nil {
		errs.Add("network", err)
	} else {
		elapsed := now.Sub(m.prevAt).Seconds()
		next := make(map[string]netPrev, len(counters))
		for _, counter := range counters {
			if skipIface(counter.Name) {
				continue
			}

			stat := NetworkStats{
				Interface: counter.Name,
				BytesRecv: counter.BytesRecv,
				BytesSent: counter.BytesSent,
			}
			if previous, ok := m.prevNet[counter.Name]; ok && elapsed > 0 {
				if counter.BytesRecv >= previous.recv {
					stat.ReceiveBPS = float64(counter.BytesRecv-previous.recv) * 8 / elapsed
				}
				if counter.BytesSent >= previous.sent {
					stat.SendBPS = float64(counter.BytesSent-previous.sent) * 8 / elapsed
				}
			}

			next[counter.Name] = netPrev{recv: counter.BytesRecv, sent: counter.BytesSent}
			res.Network = append(res.Network, stat)
		}
		m.prevNet = next
		m.prevAt = now
	}

	// Slow tier: do not refresh expensive metrics unless a client has read recently.
	if m.active(now) {
		m.refreshSlow(ctx, now, errs)
	}

	if m.slow.disks != nil {
		res.Disk = m.slow.disks
	}
	if m.slow.procs != nil {
		res.Processes = m.slow.procs
	}
	res.ProcessTotal = m.slow.procTotal
	res.TCPConnections = m.slow.conns

	return Response{
		CollectedAt: now.UTC().Format(time.RFC3339Nano),
		Collection: Collection{
			Partial: len(errs.Errors) > 0,
			Errors:  errs.Errors,
		},
		System: res,
		OS: OSStats{
			CPU:      res.CPU.UsagePercent,
			RAM:      res.Memory.UsedBytes,
			TotalRAM: res.Memory.TotalBytes,
			LoadAvg:  res.LoadAverage.Load1,
			Conns:    res.TCPConnections,
		},
	}
}

func (m *Monitor) loadStatic(ctx context.Context, errs *MetricError) {
	info, err := host.InfoWithContext(ctx)
	if err != nil {
		errs.Add("host", err)
		return
	}

	m.static = staticInfo{
		Hostname:        info.Hostname,
		OS:              info.OS,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		BootTime:        info.BootTime,
	}
	if cores, err := cpu.CountsWithContext(ctx, true); err == nil {
		m.static.Cores = cores
	}
	m.staticOK = true
}

func (m *Monitor) refreshSlow(ctx context.Context, now time.Time, errs *MetricError) {
	s := &m.slow

	// Cache partition enumeration longer than disk usage values.
	if now.Sub(s.disksAt) >= diskEvery {
		if s.parts == nil || now.Sub(s.partsAt) >= partsEvery {
			if partitions, err := disk.PartitionsWithContext(ctx, false); err != nil {
				errs.Add("disk_partitions", err)
			} else {
				s.parts = dedupePartitions(partitions)
				s.partsAt = now
			}
		}

		out := make([]DiskStats, 0, len(s.parts))
		for _, partition := range s.parts {
			usage, err := disk.UsageWithContext(ctx, partition.Mountpoint)
			if err != nil {
				errs.Add("disk:"+partition.Mountpoint, err)
				continue
			}
			out = append(out, DiskStats{
				Device:      partition.Device,
				Mountpoint:  partition.Mountpoint,
				Fstype:      partition.Fstype,
				UsedBytes:   usage.Used,
				TotalBytes:  usage.Total,
				FreeBytes:   usage.Free,
				UsedPercent: usage.UsedPercent,
			})
		}
		s.disks = out
		s.disksAt = now
	}

	if now.Sub(s.connsAt) >= connsEvery {
		if count, err := countTCP(ctx); err != nil {
			errs.Add("tcp_connections", err)
		} else {
			s.conns = count
		}
		s.connsAt = now
	}

	if now.Sub(s.procAttemptAt) >= processCollectionInterval() {
		s.procAttemptAt = now
		procs, total, err := m.collectProcessesPlatform(ctx, now)
		if err != nil {
			errs.Add("processes", err)
			// Retain the last successful result and CPU samples after a failed attempt.
			return
		}
		s.procs = procs
		s.procTotal = total
		s.procsAt = now
	}
}

// collectProcessesPortable is used by Linux and macOS. It performs one process
// enumeration, reads name/RSS to rank candidates, then queries CPU only for Top 50
// and username/thread details only for Top 10.
func (m *Monitor) collectProcessesPortable(ctx context.Context, now time.Time) ([]ProcessStats, int, error) {
	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, 0, err
	}

	candidates := make([]processCandidate, 0, len(procs))
	livePIDs := make(map[int32]struct{}, len(procs))

	for _, proc := range procs {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		livePIDs[proc.Pid] = struct{}{}

		name, err := proc.NameWithContext(ctx)
		if err != nil {
			continue // processes can exit or deny access during enumeration
		}
		memory, err := proc.MemoryInfoWithContext(ctx)
		if err != nil || memory == nil {
			continue
		}

		candidates = append(candidates, processCandidate{
			stat: ProcessStats{
				PID:      proc.Pid,
				Name:     name,
				RSSBytes: memory.RSS,
			},
			proc: proc,
		})
	}

	return m.finishProcessCandidates(ctx, now, candidates, len(procs), livePIDs, nil, false)
}

func (m *Monitor) finishProcessCandidates(
	ctx context.Context,
	now time.Time,
	candidates []processCandidate,
	total int,
	livePIDs map[int32]struct{},
	threadCounts map[int32]int32,
	threadsFromSnapshot bool,
) ([]ProcessStats, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].stat.RSSBytes > candidates[j].stat.RSSBytes
	})
	if len(candidates) > topProcs {
		candidates = candidates[:topProcs]
	}

	// Keep only baselines for PIDs that still exist. A PID that temporarily falls
	// outside Top 50 keeps its last sample; when it returns, the longer elapsed
	// sample interval is used rather than the last collection-attempt interval.
	if m.procCPUSamples == nil {
		m.procCPUSamples = make(map[int32]processCPUSample)
	}
	for pid := range m.procCPUSamples {
		if _, alive := livePIDs[pid]; !alive {
			delete(m.procCPUSamples, pid)
		}
	}

	out := make([]ProcessStats, len(candidates))
	for i := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}

		candidate := &candidates[i]
		if times, err := candidate.proc.TimesWithContext(ctx); err == nil && times != nil {
			createdAt, _ := candidate.proc.CreateTimeWithContext(ctx)
			candidate.stat.CPUPercent = m.sampleProcessCPU(
				candidate.stat.PID,
				createdAt,
				times.User+times.System,
				now,
			)
		}

		if i < detailProcs {
			candidate.stat.Username, _ = candidate.proc.UsernameWithContext(ctx)
			if threadsFromSnapshot {
				candidate.stat.Threads = threadCounts[candidate.stat.PID]
			} else if threads, err := candidate.proc.NumThreadsWithContext(ctx); err == nil {
				candidate.stat.Threads = threads
			}
		}
		out[i] = candidate.stat
	}

	return out, total, nil
}

func (m *Monitor) sampleProcessCPU(pid int32, createdAt int64, totalSeconds float64, now time.Time) float64 {
	previous, ok := m.procCPUSamples[pid]
	m.procCPUSamples[pid] = processCPUSample{
		createdAt:    createdAt,
		totalSeconds: totalSeconds,
		sampledAt:    now,
	}

	// PID values are reused. A changed creation timestamp means this is a new process.
	if !ok || (createdAt != 0 && previous.createdAt != 0 && createdAt != previous.createdAt) || totalSeconds < previous.totalSeconds {
		return 0
	}
	elapsed := now.Sub(previous.sampledAt).Seconds()
	if elapsed <= 0 {
		return 0
	}
	return (totalSeconds - previous.totalSeconds) / elapsed * 100
}

func skipIface(name string) bool {
	return name == "lo" ||
		strings.Contains(strings.ToLower(name), "loopback") ||
		strings.HasPrefix(name, "veth") ||
		strings.HasPrefix(name, "docker") ||
		strings.HasPrefix(name, "br-")
}

func dedupePartitions(in []disk.PartitionStat) []disk.PartitionStat {
	seen := make(map[string]struct{}, len(in))
	out := make([]disk.PartitionStat, 0, len(in))
	for _, partition := range in {
		// A single device may legitimately be mounted at multiple mountpoints.
		key := partition.Device + "\x00" + partition.Mountpoint
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, partition)
	}
	return out
}

func countTCP(ctx context.Context) (int, error) {
	if runtime.GOOS == "linux" {
		total := 0
		for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
			count, err := countLines(path)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return 0, err
			}
			total += count
		}
		return total, nil
	}

	connections, err := gonet.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return 0, err
	}
	return len(connections), nil
}

func countLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	if count > 0 {
		count-- // exclude header row
	}
	return count, nil
}

func (m *Monitor) Start(ctx context.Context, interval time.Duration) {
	m.startOnce.Do(func() {
		if ctx == nil {
			ctx = context.Background()
		}
		if interval <= 0 {
			interval = fastEvery
		}

		// Establish a non-blocking CPU baseline before the first snapshot.
		_, _ = cpu.PercentWithContext(ctx, 0, true)
		m.update(ctx)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.update(ctx)
			}
		}
	})
}

func (m *Monitor) update(ctx context.Context) {
	response := m.Collect(ctx)
	m.mu.Lock()
	m.latest = response
	m.seq++
	m.ready = true
	m.mu.Unlock()
}

func (m *Monitor) Get() (Response, bool) {
	m.touch()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.latest, m.ready
}

// Payload returns cached JSON. It marshals at most once for each monitor update.
func (m *Monitor) Payload() ([]byte, uint64, bool) {
	m.touch()
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.ready {
		return nil, 0, false
	}
	if m.payloadSeq != m.seq {
		payload, err := json.Marshal(m.latest)
		if err != nil {
			return nil, 0, false
		}
		m.payload = payload
		m.payloadSeq = m.seq
	}
	return m.payload, m.seq, true
}

func MonitorService(c fiber.Ctx) error {
	m := GetMonitor()
	if m == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  false,
			"message": "monitor service not initialized",
		})
	}

	payload, _, ready := m.Payload()
	if !ready {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  false,
			"message": "VPS metrics are initializing",
		})
	}

	if c.Query("stream") != "true" {
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		return c.Status(fiber.StatusOK).Send(payload)
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	return c.SendStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(fastEvery)
		defer ticker.Stop()

		var lastSeq uint64
		for {
			data, seq, ok := m.Payload()
			switch {
			case !ok:
				if _, err := fmt.Fprint(w, ": waiting for metrics\n\n"); err != nil {
					return
				}
			case seq != lastSeq:
				if _, err := fmt.Fprintf(w, "event: metrics\ndata: %s\n\n", data); err != nil {
					return
				}
				lastSeq = seq
			default:
				if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
					return
				}
			}

			if err := w.Flush(); err != nil {
				return
			}
			<-ticker.C
		}
	})
}
