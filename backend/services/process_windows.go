//go:build windows

package services

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	th32csSnapProcess = 0x00000002
	errorNoMoreFiles  = syscall.Errno(18)
	maxPath           = 260
)

var (
	kernel32DLL                = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelpSnapshot = kernel32DLL.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW        = kernel32DLL.NewProc("Process32FirstW")
	procProcess32NextW         = kernel32DLL.NewProc("Process32NextW")
)

// PROCESSENTRY32 layout from the Windows Tool Help API.
// ULONG_PTR (DefaultHeapID) is uintptr so this layout works on 32- and 64-bit Go.
type processEntry32 struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriorityBase    int32
	Flags           uint32
	ExeFile         [maxPath]uint16
}

type windowsProcessEntry struct {
	pid     int32
	name    string
	threads int32
}

// collectProcessesPlatform uses one Toolhelp process snapshot for PID, image name,
// and thread count. It then reads RSS for ranking, CPU time for Top 50, and
// username only for Top 10. This avoids calling NumThreadsWithContext repeatedly;
// gopsutil's Windows implementation creates another Toolhelp snapshot per call.
func (m *Monitor) collectProcessesPlatform(ctx context.Context, now time.Time) ([]ProcessStats, int, error) {
	entries, err := windowsProcessSnapshot(ctx)
	if err != nil {
		return nil, 0, err
	}

	candidates := make([]processCandidate, 0, len(entries))
	livePIDs := make(map[int32]struct{}, len(entries))
	threadCounts := make(map[int32]int32, len(entries))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}

		livePIDs[entry.pid] = struct{}{}
		threadCounts[entry.pid] = entry.threads

		// NewProcessWithContext validates the PID and records creation time. That
		// creation time also protects gopsutil's later process queries against PID reuse.
		proc, err := process.NewProcessWithContext(ctx, entry.pid)
		if err != nil {
			continue // process may have exited between snapshot and inspection
		}

		memory, err := proc.MemoryInfoWithContext(ctx)
		if err != nil || memory == nil {
			continue // access denied/system process/exited process
		}

		candidates = append(candidates, processCandidate{
			stat: ProcessStats{
				PID:      entry.pid,
				Name:     entry.name,
				RSSBytes: memory.RSS,
			},
			proc: proc,
		})
	}

	return m.finishProcessCandidates(ctx, now, candidates, len(entries), livePIDs, threadCounts, true)
}

func windowsProcessSnapshot(ctx context.Context) ([]windowsProcessEntry, error) {
	handle, _, callErr := procCreateToolhelpSnapshot.Call(th32csSnapProcess, 0)
	if handle == ^uintptr(0) {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot: %w", windowsCallError(callErr))
	}
	defer syscall.CloseHandle(syscall.Handle(handle))

	var entry processEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	ok, _, callErr := procProcess32FirstW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	runtime.KeepAlive(&entry)
	if ok == 0 {
		if errors.Is(windowsCallError(callErr), errorNoMoreFiles) {
			return make([]windowsProcessEntry, 0), nil
		}
		return nil, fmt.Errorf("Process32FirstW: %w", windowsCallError(callErr))
	}

	entries := make([]windowsProcessEntry, 0, 128)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		entries = append(entries, windowsProcessEntry{
			pid:     int32(entry.ProcessID),
			name:    syscall.UTF16ToString(entry.ExeFile[:]),
			threads: int32(entry.Threads),
		})

		ok, _, callErr = procProcess32NextW.Call(handle, uintptr(unsafe.Pointer(&entry)))
		runtime.KeepAlive(&entry)
		if ok == 0 {
			if errors.Is(windowsCallError(callErr), errorNoMoreFiles) {
				break
			}
			return nil, fmt.Errorf("Process32NextW: %w", windowsCallError(callErr))
		}
	}

	return entries, nil
}

func windowsCallError(err error) error {
	if errno, ok := err.(syscall.Errno); ok {
		if errno != 0 {
			return errno
		}
		return errors.New("Windows API call failed without an error code")
	}
	if err != nil {
		return err
	}
	return errors.New("Windows API call failed")
}
