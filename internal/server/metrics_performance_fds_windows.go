//go:build windows

package server

// Windows has no RLIMIT_NOFILE; omit the file-descriptor gauge.
func getOpenFDs() int { return -1 }
