//go:build windows

package tun

import (
	"context"
	"errors"
	"net"

	"github.com/tiredvpn/tiredvpn/internal/strategy"
)

// The Android host control protocol is built on Unix-domain sockets and
// SCM_RIGHTS descriptor passing, neither of which exists on Windows. These
// declarations keep the shared client configuration mapping compiling; asking
// for the Android control-socket mode on Windows fails closed.

type ReconnectResult struct {
	Conn        net.Conn
	ServerIP    net.IP
	AssignedIP  net.IP
	ServerIP6   net.IP
	AssignedIP6 net.IP
}

type ConnectionMetadata struct {
	Strategy  string
	LatencyMs int64
	Attempts  int
}

type HandshakeOutcome int

const (
	HandshakeAnsweredOutcome HandshakeOutcome = iota + 1
	HandshakeUnansweredOutcome
	HandshakeFailedOutcome
)

type ControlConfig struct {
	ServerAddr string
	Secret     string
	MTU        int
	DNS        string
	Routes     string
	DualStack  bool

	ConnectFn  func(ctx context.Context) (assignedIP, serverIP net.IP, conn net.Conn, err error)
	StartVPNFn func(tunFd int, localIP, remoteIP net.IP, conn net.Conn) error

	ReconnectFn         func(ctx context.Context, currentIP net.IP, mtu int, networkChanged bool) (ReconnectResult, error)
	GetConnectionInfoFn func() ConnectionMetadata
	SessionEndedFn      func(RelaySessionEnd)
	DisconnectedFn      func()
	ConnectRequestedFn  func()
	HandshakeOutcomeFn  func(outcome HandshakeOutcome, err error) error
	NetworkFn           func(id string)
	SessionStrategyFn   func() strategy.Strategy
}

type ControlServer struct{}

func NewControlServer(string, *ControlConfig) (*ControlServer, error) {
	return nil, errors.New("Android control-socket mode is not supported on Windows")
}

func (cs *ControlServer) Run(context.Context) error { return nil }
func (cs *ControlServer) Close() error              { return nil }

func releaseReceivedFd(int) {}
