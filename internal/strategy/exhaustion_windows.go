//go:build windows

package strategy

// IP_HDRINCL on Winsock. The syscall package does not expose the BSD socket
// option constants on Windows.
const ipHeaderIncluded = 2
