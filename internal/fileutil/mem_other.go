//go:build !linux

package fileutil

// totalMemory is a no-op on platforms without syscall.Sysinfo.
func totalMemory() uint64 { return 0 }
