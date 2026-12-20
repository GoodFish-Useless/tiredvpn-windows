//go:build windows

package server

import "errors"

func (procHost) nofileSoft() (uint64, error) {
	return 0, errors.New("RLIMIT_NOFILE does not exist on Windows")
}
