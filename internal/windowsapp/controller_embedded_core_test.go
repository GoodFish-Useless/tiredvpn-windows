package windowsapp

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/tiredvpn/tiredvpn/internal/client"
)

func runEmbeddedCoreForTest(ctx context.Context) error {
	cfg := &client.Config{
		ListenAddr:   "127.0.0.1:0",
		ServerAddr:   "127.0.0.1:1",
		Secret:       "test-only-secret",
		StrategyName: "reality",
	}
	return client.RunWithContext(ctx, cfg)
}

func containsText(s, sub string) bool { return strings.Contains(s, sub) }

func fmtSscanfPort(addr string, port *int) (int, error) {
	idx := strings.LastIndexByte(addr, ':')
	if idx < 0 {
		return 0, fmt.Errorf("no port in %q", addr)
	}
	p, err := strconv.Atoi(addr[idx+1:])
	if err != nil {
		return 0, err
	}
	*port = p
	return p, nil
}
