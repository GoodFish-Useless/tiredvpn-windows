//go:build !windows

package strategy

import "syscall"

const ipHeaderIncluded = syscall.IP_HDRINCL
