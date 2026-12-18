//go:build darwin

package services

import (
	"context"
	"time"
)

// macOS uses gopsutil's Darwin process implementation. The same staged policy
// is used as Linux, with a longer refresh interval configured in monitor.go.
func (m *Monitor) collectProcessesPlatform(ctx context.Context, now time.Time) ([]ProcessStats, int, error) {
	return m.collectProcessesPortable(ctx, now)
}
