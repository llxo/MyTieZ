//go:build !windows

package sys

const MemoryTrimThresholdBytes = 128 << 20

// ProcessMemoryStats holds OS-level working set and private commit metrics.
type ProcessMemoryStats struct {
	WorkingSetBytes     uint64
	PeakWorkingSetBytes uint64
	PrivateCommitBytes  uint64
	PeakCommitBytes     uint64
}

// ProcessMemory returns zeroed counters on non-Windows platforms.
func ProcessMemory() ProcessMemoryStats { return ProcessMemoryStats{} }

// WorkingSetBytes returns 0 on non-Windows platforms.
func WorkingSetBytes() uintptr { return 0 }

// TrimMemory is a no-op on non-Windows platforms.
func TrimMemory() bool { return false }

// TrimIdleMemory is a no-op on non-Windows platforms.
func TrimIdleMemory() bool { return false }
