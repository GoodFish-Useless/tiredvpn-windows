//go:build !windows

package server

import "syscall"

// getOpenFDs returns the soft file-descriptor limit. The Linux server has
// historically exposed this placeholder rather than a live FD count.
func getOpenFDs() int {
	var rLimit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rLimit); err != nil {
		return -1
	}
	return int(rLimit.Cur)
}
