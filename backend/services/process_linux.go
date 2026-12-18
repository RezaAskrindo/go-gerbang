//go:build linux

package services

import (
	"context"
	"time"
)

// Linux process collection uses gopsutil's process enumeration (procfs-backed).
// CPU time is queried only for the 50 largest processes; username and thread
// details are queried only for the 10 largest processes.
func (m *Monitor) collectProcessesPlatform(ctx context.Context, now time.Time) ([]ProcessStats, int, error) {
	return m.collectProcessesPortable(ctx, now)
}
