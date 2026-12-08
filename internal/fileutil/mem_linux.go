//go:build linux

package fileutil

import "syscall"

// totalMemory returns the amount of physical memory in bytes, or 0 when it
// cannot be determined.
func totalMemory() uint64 {
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return 0
	}
	return info.Totalram * uint64(info.Unit)
}
