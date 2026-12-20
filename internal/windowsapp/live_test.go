package windowsapp

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLiveTiredVPNConnectivity is opt-in: it uses a real TiredVPN endpoint
// supplied through env vars and is intentionally skipped by normal test runs.
// It verifies the same path the desktop Connect button uses: embedded core,
// local mixed proxy, metrics, exit-IP probe and graceful shutdown.
func TestLiveTiredVPNConnectivity(t *testing.T) {
	if os.Getenv("TIREDVPN_LIVE_TEST") != "1" {
		t.Skip("set TIREDVPN_LIVE_TEST=1 and the TIREDVPN_LIVE_* variables to run a live connection")
	}
	server := strings.TrimSpace(os.Getenv("TIREDVPN_LIVE_SERVER"))
	secret := strings.TrimSpace(os.Getenv("TIREDVPN_LIVE_SECRET"))
	if server == "" || secret == "" {
		t.Fatalf("TIREDVPN_LIVE_SERVER and TIREDVPN_LIVE_SECRET are required")
	}
	cover := strings.TrimSpace(os.Getenv("TIREDVPN_LIVE_COVER"))
	if cover == "" {
		cover = "www.cloudflare.com"
	}
	strategy := strings.TrimSpace(os.Getenv("TIREDVPN_LIVE_STRATEGY"))
	if strategy == "" {
		strategy = "reality"
	}
	var sni []string
	for _, item := range strings.Split(os.Getenv("TIREDVPN_LIVE_SNI"), ",") {
		if item = strings.TrimSpace(item); item != "" {
			sni = append(sni, item)
		}
	}

	c, err := NewController(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.logs.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	s := c.GetState().Settings
	s.LocalPort = port
	s.AutoSystemProxy = false
	s.DebugLogs = true
	if _, err := c.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	p, err := c.AddProfile(ProfileInput{
		Name:       "live smoke test",
		Server:     server,
		Secret:     secret,
		CoverHost:  cover,
		SNI:        sni,
		Strategy:   strategy,
		Fallback:   false,
		QUIC:       false,
		PreferIPv6: true,
		FallbackV4: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(p.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	deadline := time.Now().Add(75 * time.Second)
	var last RuntimeState
	for time.Now().Before(deadline) {
		last = c.GetState()
		if last.Status == statusConnected && last.ExitIP != "" {
			break
		}
		if last.Status == statusError {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if last.Status != statusConnected || last.ExitIP == "" {
		logs := c.GetLogs()
		start := len(logs) - 25
		if start < 0 {
			start = 0
		}
		for _, entry := range logs[start:] {
			t.Logf("%s %-5s %s", entry.Time, strings.ToUpper(entry.Level), entry.Message)
		}
		t.Fatalf("live connection did not become healthy: status=%s error=%s exitIP=%s port=%s",
			last.Status, last.LastError, last.ExitIP, strconv.Itoa(port))
	}
	t.Logf("live connection healthy: exit=%s strategy=%s(%s) mode=%s uptime=%s server=%s",
		last.ExitIP, last.StrategyName, last.StrategyID, last.Mode,
		time.Duration(last.UptimeSeconds)*time.Second, server)
	// Give metrics one more second to show traffic counters, then verify that
	// Stop returns without killing the process (this test function continuing
	// is itself the regression check for the old os.Exit call).
	time.Sleep(1200 * time.Millisecond)
	if err := c.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if st := c.GetState(); st.Running || st.Status == statusError {
		t.Fatalf("state after Stop: %+v", st)
	}
	fmt.Printf("live smoke OK: exit %s via %s\n", last.ExitIP, last.StrategyName)
}
