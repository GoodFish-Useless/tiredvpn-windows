package windowsapp

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testProfileInput() ProfileInput {
	return ProfileInput{
		Name:       "Tokyo Test",
		Server:     "203.0.113.42:443",
		Secret:     "test-only-super-secret-shared-key",
		CoverHost:  "www.cloudflare.com",
		SNI:        []string{"www.cloudflare.com", " www.cloudflare.com ", ""},
		Strategy:   "reality",
		Fallback:   false,
		QUIC:       false,
		PreferIPv6: true,
		FallbackV4: true,
		RTT:        false,
	}
}

func TestDpapiRoundTrip(t *testing.T) {
	plain := "test-only-super-secret-shared-key"
	enc, err := protectSecret(plain)
	if err != nil {
		t.Fatalf("protectSecret: %v", err)
	}
	if enc == plain || !strings.HasPrefix(enc, "dpapi:") {
		t.Fatalf("ciphertext is not DPAPI-wrapped: %q", enc)
	}
	if strings.Contains(enc, plain) {
		t.Fatalf("ciphertext contains plaintext")
	}
	got, err := unprotectSecret(enc)
	if err != nil {
		t.Fatalf("unprotectSecret: %v", err)
	}
	if got != plain {
		t.Fatalf("round trip = %q, want %q", got, plain)
	}
	if _, err := unprotectSecret("not-dpapi"); err == nil {
		t.Fatalf("unprotectSecret should reject unknown formats")
	}
}

func TestControllerProfileLifecycleAndEncryptedPersistence(t *testing.T) {
	dir := t.TempDir()
	c, err := NewController(dir, "test")
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	defer c.logs.Close()

	if st := c.GetState(); st.Status != statusDisconnected || len(st.Profiles) != 0 {
		t.Fatalf("fresh state = %+v", st)
	}

	input := testProfileInput()
	p, err := c.AddProfile(input)
	if err != nil {
		t.Fatalf("AddProfile: %v", err)
	}
	if p.Secret != "" {
		t.Fatalf("public profile leaked secret")
	}
	if !p.SecretSet || p.Name != "Tokyo Test" || p.Server != "203.0.113.42:443" {
		t.Fatalf("profile = %+v", p)
	}
	if len(p.SNI) != 1 || p.SNI[0] != "www.cloudflare.com" {
		t.Fatalf("SNI not trimmed/deduplicated: %#v", p.SNI)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if strings.Contains(string(raw), input.Secret) {
		t.Fatalf("config.json contains plaintext secret")
	}
	if !strings.Contains(string(raw), `"secretEnc": "dpapi:`) {
		t.Fatalf("config.json has no DPAPI ciphertext")
	}

	// Updating without a secret keeps the existing secret.
	update := input
	update.Secret = ""
	update.Name = "Tokyo Renamed"
	if _, err := c.UpdateProfile(p.ID, update); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	st := c.GetState()
	if got := st.Profiles[0]; got.Name != "Tokyo Renamed" || !got.SecretSet || got.Secret != "" {
		t.Fatalf("updated public profile = %+v", got)
	}

	// A new controller (new process) decrypts the same secret.
	c.logs.Close()
	c2, err := NewController(dir, "test")
	if err != nil {
		t.Fatalf("reload controller: %v", err)
	}
	defer c2.logs.Close()
	st2 := c2.GetState()
	if len(st2.Profiles) != 1 || st2.Profiles[0].ID != p.ID || !st2.Profiles[0].SecretSet {
		t.Fatalf("reloaded state = %+v", st2)
	}
	if c2.profiles[0].Secret != input.Secret {
		t.Fatalf("reloaded secret = %q, want original", c2.profiles[0].Secret)
	}

	urlText, err := c2.ExportConnectionURL(p.ID)
	if err != nil {
		t.Fatalf("ExportConnectionURL: %v", err)
	}
	u, err := url.Parse(urlText)
	if err != nil {
		t.Fatalf("parse exported url: %v", err)
	}
	if u.Scheme != "tired" || u.Query().Get("secret") != input.Secret {
		t.Fatalf("exported url = %q", urlText)
	}
	if u.Query().Get("cover") != "www.cloudflare.com" || u.Query().Get("sni") != "www.cloudflare.com" {
		t.Fatalf("exported cover/sni wrong: %q", urlText)
	}

	imported, err := c2.ImportConnectionURL(urlText)
	if err != nil {
		t.Fatalf("ImportConnectionURL: %v", err)
	}
	if imported.ID == p.ID || imported.Server != input.Server || imported.Strategy != input.Strategy || imported.Secret != "" {
		t.Fatalf("imported = %+v", imported)
	}
	if len(c2.profiles) != 2 || c2.profiles[1].Secret != input.Secret {
		t.Fatalf("imported secret not kept: %+v", c2.GetState().Profiles)
	}
	if err := c2.SelectProfile(imported.ID); err != nil {
		t.Fatalf("SelectProfile: %v", err)
	}
	if st := c2.GetState(); st.SelectedProfileID != imported.ID {
		t.Fatalf("selection not updated")
	}
	if err := c2.DeleteProfile(p.ID); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}
	if st := c2.GetState(); len(st.Profiles) != 1 || st.Profiles[0].ID != imported.ID {
		t.Fatalf("state after delete = %+v", st)
	}
}

func TestProfileValidationAndServerNormalization(t *testing.T) {
	c, err := NewController(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.logs.Close()

	if _, err := c.AddProfile(ProfileInput{Server: "vpn.example.com", Secret: ""}); err == nil {
		t.Fatalf("missing secret should fail")
	}
	if _, err := c.AddProfile(ProfileInput{Server: "vpn.example.com:99999", Secret: "x"}); err == nil {
		t.Fatalf("bad port should fail")
	}
	in := testProfileInput()
	in.Server = "vpn.example.com"
	p, err := c.AddProfile(in)
	if err != nil {
		t.Fatalf("AddProfile: %v", err)
	}
	if p.Server != "vpn.example.com:443" {
		t.Fatalf("bare host normalized to %q", p.Server)
	}
	if _, err := c.AddProfile(ProfileInput{Server: "[2001:db8::1]:443", Secret: "x", Name: "v6"}); err != nil {
		t.Fatalf("IPv6 server rejected: %v", err)
	}
	if got, err := normalizeServer("[2001:db8::1]"); err != nil || got != "[2001:db8::1]:443" {
		t.Fatalf("IPv6 literal normalize = %q, %v", got, err)
	}
	for _, bad := range []string{"", "host:0", "host:70000", "http://vpn.example.com", "bad host"} {
		if _, err := normalizeServer(bad); err == nil {
			t.Fatalf("normalizeServer(%q) should fail", bad)
		}
	}
}

func TestParseConnectionURLErrors(t *testing.T) {
	good := "tired://vpn.example.com:443?secret=s3cr3t&strategy=reality&quic=true&cover=www.cloudflare.com&sni=www.cloudflare.com,www.example.org&fallback=false&rtt=true"
	in, err := parseConnectionURL(good)
	if err != nil {
		t.Fatalf("parse good url: %v", err)
	}
	if in.Server != "vpn.example.com:443" || in.Secret != "s3cr3t" || in.Strategy != "reality" ||
		!in.QUIC || in.CoverHost != "www.cloudflare.com" || len(in.SNI) != 2 || in.Fallback || !in.RTT {
		t.Fatalf("parsed = %+v", in)
	}
	for _, bad := range []string{
		"",
		"https://vpn.example.com/?secret=s",
		"tired://vpn.example.com:443?strategy=reality",
		"tired://vpn.example.com:0?secret=s",
		"tired:///missing?secret=s",
	} {
		if _, err := parseConnectionURL(bad); err == nil {
			t.Fatalf("parseConnectionURL(%q) should fail", bad)
		}
	}
}

func TestSettingsValidationAndLockedFields(t *testing.T) {
	c, err := NewController(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.logs.Close()

	if _, err := c.UpdateSettings(Settings{LocalPort: 80, TunIPv6: "dual", TunMTU: 1280, ReprobeMinutes: 5, Theme: "dark"}); err == nil {
		t.Fatalf("port 80 should be rejected")
	}
	s := c.GetState().Settings
	s.LocalPort = 18123
	got, err := c.UpdateSettings(s)
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if got.LocalPort != 18123 {
		t.Fatalf("port not saved: %+v", got)
	}
	// Simulate an active run so the locked-field policy can be exercised
	// without starting real sockets.
	c.mu.Lock()
	c.run = &runState{status: statusConnected, done: make(chan struct{})}
	c.mu.Unlock()
	locked := c.GetState().Settings
	locked.LocalPort = 18124
	if _, err := c.UpdateSettings(locked); err == nil || !strings.Contains(err.Error(), "断开连接") {
		t.Fatalf("locked localPort change should fail, got %v", err)
	}
	live := c.GetState().Settings
	live.AutoConnect = true
	if _, err := c.UpdateSettings(live); err != nil {
		t.Fatalf("live-updatable setting should work while running: %v", err)
	}
	c.mu.Lock()
	c.run = nil
	c.mu.Unlock()
}

func TestParseMetrics(t *testing.T) {
	text := `# HELP tiredvpn_local_info Client information
# TYPE tiredvpn_local_info gauge
tiredvpn_local_info{version="1.11.9",mode="proxy"} 1
tiredvpn_local_uptime_seconds 42
tiredvpn_local_last_connect_timestamp_seconds 1700000000
tiredvpn_local_connections_total 17
tiredvpn_local_connections_active 3
tiredvpn_local_connections_failed_total 2
tiredvpn_local_bytes_sent_total 1111
tiredvpn_local_bytes_received_total 2222
tiredvpn_local_strategy_current{id="reality",name="REALITY Protocol"} 1
tiredvpn_local_strategy_available{id="reality",name="REALITY Protocol"} 1
tiredvpn_local_strategy_confidence{id="reality"} 0.93
tiredvpn_local_strategy_success_total{id="reality"} 9
tiredvpn_local_strategy_failure_total{id="reality"} 1
tiredvpn_local_strategy_latency_seconds{id="reality"} 0.087
tiredvpn_local_circuit_state{id="reality"} 0
tiredvpn_local_strategy_available{id="http2_stego",name="HTTP/2 Steganography"} 0
tiredvpn_local_circuit_state{id="http2_stego"} 2
`
	snap := parseMetrics(text)
	if snap.Version != "1.11.9" || snap.Mode != "proxy" || snap.UptimeSeconds != 42 || snap.LastConnect != 1700000000 ||
		snap.ConnectionsTotal != 17 || snap.ConnectionsActive != 3 || snap.ConnectionsFailed != 2 ||
		snap.BytesSent != 1111 || snap.BytesReceived != 2222 ||
		snap.CurrentStrategyID != "reality" || snap.CurrentStrategyName != "REALITY Protocol" {
		t.Fatalf("snapshot = %+v", snap)
	}
	if len(snap.Strategies) != 2 {
		t.Fatalf("strategies = %+v", snap.Strategies)
	}
	byID := map[string]StrategyMetric{}
	for _, m := range snap.Strategies {
		byID[m.ID] = m
	}
	r := byID["reality"]
	if !r.Available || r.Confidence != 0.93 || r.Success != 9 || r.Failure != 1 || r.LatencyMs != 87 || r.State != "closed" {
		t.Fatalf("reality metric = %+v", r)
	}
	if h := byID["http2_stego"]; h.Available || h.State != "half-open" {
		t.Fatalf("http2 metric = %+v", h)
	}
}

func TestParseExitIP(t *testing.T) {
	cases := map[string]string{
		`{"ip":"203.0.113.88"}`: "203.0.113.88",
		" 198.51.100.7 \n":      "198.51.100.7",
		`{"ip":"not-an-ip"}`:    "",
		"<html>blocked</html>":  "",
		"2001:db8::1":           "2001:db8::1",
	}
	for body, want := range cases {
		if got := parseExitIP([]byte(body)); got != want {
			t.Fatalf("parseExitIP(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestRunWithContextReturnsAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- clientRunForTest(ctx)
	}()
	// Give the embedded core time to set up its listener and manager.
	time.Sleep(350 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("embedded core returned an error: %v", err)
		}
	case <-time.After(6 * time.Second):
		t.Fatalf("embedded core did not return after context cancellation (os.Exit regression?)")
	}
}

func TestProxyBackupRoundTripOnlyWhenExplicitlyEnabled(t *testing.T) {
	if os.Getenv("TIREDVPN_TEST_SYSTEM_PROXY") != "1" {
		t.Skip("set TIREDVPN_TEST_SYSTEM_PROXY=1 to exercise the current user's Internet Settings registry")
	}
	original, err := captureSystemProxyBackup()
	if err != nil {
		t.Fatalf("capture original: %v", err)
	}
	restored := false
	defer func() {
		if !restored {
			_ = restoreSystemProxyBackup(original)
		}
	}()
	if err := applySystemProxy(59999); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !systemProxyIsOurs(59999) {
		t.Fatalf("registry does not point at our test proxy port")
	}
	if err := restoreSystemProxyBackup(original); err != nil {
		t.Fatalf("restore: %v", err)
	}
	restored = true
	after, err := captureSystemProxyBackup()
	if err != nil {
		t.Fatalf("capture after: %v", err)
	}
	if !reflect.DeepEqual(original, after) {
		a, _ := json.Marshal(original)
		b, _ := json.Marshal(after)
		t.Fatalf("proxy settings not restored exactly:\nbefore=%s\nafter=%s", a, b)
	}
}

func TestCaptureSystemProxyBackupIsReadOnly(t *testing.T) {
	backup, err := captureSystemProxyBackup()
	if err != nil {
		t.Skipf("Internet Settings is not readable in this environment: %v", err)
	}
	if backup == nil {
		t.Fatalf("capture returned nil backup without an error")
	}
	// This test intentionally only reads: applying the proxy writes HKCU and is
	// exercised by the explicitly gated test above on a normal desktop.
	if backup.EnableSet && backup.Enable > 1 {
		t.Fatalf("unexpected ProxyEnable value: %d", backup.Enable)
	}
}
