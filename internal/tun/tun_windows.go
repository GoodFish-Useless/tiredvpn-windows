//go:build windows

package tun

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tiredvpn/tiredvpn/internal/log"
	"golang.org/x/sys/windows"
	wgtun "golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

const (
	ipv6LeakRuleName           = "TiredVPN IPv6 Leak Protection"
	wintunTunnelType           = "TiredVPN"
	tiredVPNAdapterDescription = "TiredVPN Tunnel"
)

type winBypassRoute struct {
	luid    winipcfg.LUID
	prefix  netip.Prefix
	nextHop netip.Addr
}

// TUNDevice is the Windows implementation of TiredVPN's layer-3 tunnel. The
// packet data path is Wintun (through wireguard-go's tun package); addressing
// and routes use the native IP Helper API rather than platform shell commands.
type TUNDevice struct {
	name string
	dev  wgtun.Device
	luid winipcfg.LUID

	mu              sync.Mutex
	readMu          sync.Mutex
	writeMu         sync.Mutex
	mtu             int
	atomicMTU       int32
	localIP         net.IP
	remoteIP        net.IP
	localIP6        net.IP
	remoteIP6       net.IP
	routes          []string
	routes6         []string
	installedV4     []netip.Prefix
	installedV6     []netip.Prefix
	routesInstalled bool
	deferRoutes     bool

	ipv6Policy IPv6Policy
	ipv6Routes IPv6RouteSpec
	v6Enabled  bool
	v6Blocked  bool

	bypassIPs    []net.IP
	bypassRoutes []winBypassRoute
	bypassCb     func(net.IP, bool)

	closed    bool
	closeOnce sync.Once
}

// CreateTUN creates (or reuses) the dedicated Wintun adapter. Wintun needs
// administrator rights and wintun.dll next to the executable.
func CreateTUN(name string, mtu int) (*TUNDevice, error) {
	if mtu <= 0 {
		mtu = DefaultMTU
	}
	if name == "" {
		name = "TiredVPN"
	}
	wgtun.WintunTunnelType = wintunTunnelType
	// Wintun may assign a suffixed friendly name ("TiredVPN 1") even when the
	// requested name is "TiredVPN". Passing the stale requested name again
	// then creates a second Wintun adapter, leaving the old one's 10.8.0.2
	// address in place and making the new adapter fail with
	// ERROR_OBJECT_ALREADY_EXISTS. Look up the real friendly name of our
	// existing adapter first so Wintun reopens that adapter instead.
	dev, err := wgtun.CreateTUN(existingTiredVPNAdapterName(name), mtu)
	if err != nil {
		return nil, fmt.Errorf("create Wintun adapter (administrator rights and wintun.dll required): %w", err)
	}
	actualName, _ := dev.Name()
	luidProvider, ok := dev.(interface{ LUID() uint64 })
	if !ok {
		_ = dev.Close()
		return nil, errors.New("wireguard tun device does not expose its Wintun LUID")
	}
	t := &TUNDevice{
		name:      actualName,
		dev:       dev,
		luid:      winipcfg.LUID(luidProvider.LUID()),
		mtu:       mtu,
		atomicMTU: int32(mtu),
	}
	if friendly := tiredVPNAdapterFriendlyName(t.luid); friendly != "" {
		t.name = friendly
	}
	// Older releases (or a process killed while a dial was still pending)
	// could leave more than one TiredVPN adapter behind. Clear addresses and
	// routes on the other TiredVPN adapters before assigning ours; otherwise
	// Windows rejects the duplicate 10.8.0.2 entry and a stale default route
	// can compete with the new tunnel.
	cleanupStaleTiredVPNAdapters(t.luid)
	// The adapter is persistent. A previous crash can leave its routes behind
	// and a dead default route would take the whole machine offline.
	_ = t.luid.FlushRoutes(windows.AF_INET)
	_ = t.luid.FlushRoutes(windows.AF_INET6)
	_ = t.luid.FlushIPAddresses(windows.AF_INET)
	_ = t.luid.FlushIPAddresses(windows.AF_INET6)
	removeIPv6BlockRule()
	log.Info("Created Wintun device: %s (MTU=%d, LUID=%d)", actualName, mtu, uint64(t.luid))
	return t, nil
}

func isTiredVPNAdapter(adapter *winipcfg.IPAdapterAddresses) bool {
	return adapter != nil && strings.EqualFold(strings.TrimSpace(adapter.Description()), tiredVPNAdapterDescription)
}

func tiredVPNAdapters() []*winipcfg.IPAdapterAddresses {
	adapters, err := winipcfg.GetAdaptersAddresses(winipcfg.AddressFamily(windows.AF_UNSPEC), winipcfg.GAAFlagDefault)
	if err != nil {
		log.Debug("enumerate network adapters: %v", err)
		return nil
	}
	return adapters
}

// existingTiredVPNAdapterName returns the friendly name Wintun assigned to an
// existing TiredVPN adapter, if any. Reusing that exact name is what makes
// WintunCreateAdapter return the existing adapter rather than creating another.
func existingTiredVPNAdapterName(requested string) string {
	var suffixed string
	for _, adapter := range tiredVPNAdapters() {
		if !isTiredVPNAdapter(adapter) {
			continue
		}
		name := strings.TrimSpace(adapter.FriendlyName())
		if name == "" {
			continue
		}
		if strings.EqualFold(name, requested) {
			return name
		}
		if suffixed == "" {
			suffixed = name
		}
	}
	if suffixed != "" {
		return suffixed
	}
	return requested
}

func tiredVPNAdapterFriendlyName(luid winipcfg.LUID) string {
	for _, adapter := range tiredVPNAdapters() {
		if adapter.LUID == luid {
			return strings.TrimSpace(adapter.FriendlyName())
		}
	}
	return ""
}

func cleanupStaleTiredVPNAdapters(keep winipcfg.LUID) {
	for _, adapter := range tiredVPNAdapters() {
		if adapter.LUID == keep || !isTiredVPNAdapter(adapter) {
			continue
		}
		log.Warn("Cleaning stale TiredVPN adapter state: %s (LUID=%d)", adapter.FriendlyName(), uint64(adapter.LUID))
		_ = adapter.LUID.FlushRoutes(windows.AF_INET)
		_ = adapter.LUID.FlushRoutes(windows.AF_INET6)
		_ = adapter.LUID.FlushIPAddresses(windows.AF_INET)
		_ = adapter.LUID.FlushIPAddresses(windows.AF_INET6)
	}
}

// setIPAddresses applies Windows' own recovery pattern for duplicate unicast
// addresses: another (usually stale, disconnected) interface holding the same
// address makes CreateUnicastIpAddressEntry fail with ERROR_OBJECT_ALREADY_EXISTS.
// Clear stale TiredVPN adapter state and disconnected duplicates, then retry.
func (t *TUNDevice) setIPAddresses(family winipcfg.AddressFamily, addresses []netip.Prefix) error {
	err := t.luid.SetIPAddressesForFamily(family, addresses)
	if err == nil {
		return nil
	}
	if !errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
		return err
	}
	log.Warn("Wintun %s: address already exists (family=%d); cleaning stale adapter state and retrying", t.name, family)
	cleanupStaleTiredVPNAdapters(t.luid)
	if err = t.luid.SetIPAddressesForFamily(family, addresses); err == nil {
		return nil
	}
	if errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
		cleanupAddressesOnDisconnectedInterfaces(family, addresses)
		for _, prefix := range addresses {
			_ = t.luid.DeleteIPAddress(prefix)
		}
		err = t.luid.SetIPAddressesForFamily(family, addresses)
	}
	return err
}

// cleanupAddressesOnDisconnectedInterfaces mirrors the workaround used by
// WireGuard for Windows for the same Windows error.
func cleanupAddressesOnDisconnectedInterfaces(family winipcfg.AddressFamily, addresses []netip.Prefix) {
	if len(addresses) == 0 {
		return
	}
	wanted := make(map[netip.Addr]bool, len(addresses))
	for _, prefix := range addresses {
		wanted[prefix.Addr().Unmap()] = true
	}
	adapters, err := winipcfg.GetAdaptersAddresses(family, winipcfg.GAAFlagDefault)
	if err != nil {
		return
	}
	for _, iface := range adapters {
		if iface.OperStatus == winipcfg.IfOperStatusUp {
			continue
		}
		for address := iface.FirstUnicastAddress; address != nil; address = address.Next {
			ip, ok := netip.AddrFromSlice(address.Address.IP())
			if !ok || !wanted[ip.Unmap()] {
				continue
			}
			stale := netip.PrefixFrom(ip, int(address.OnLinkPrefixLength))
			log.Info("Cleaning stale address %s from disconnected interface %q", stale, iface.FriendlyName())
			_ = iface.LUID.DeleteIPAddress(stale)
		}
	}
}

func (t *TUNDevice) Name() string { return t.name }

func (t *TUNDevice) MTU() int {
	if m := int(atomic.LoadInt32(&t.atomicMTU)); m > 0 {
		return m
	}
	return t.mtu
}

func (t *TUNDevice) File() *os.File { return nil }

func (t *TUNDevice) Read(p []byte) (int, error) {
	t.readMu.Lock()
	defer t.readMu.Unlock()
	if len(p) == 0 {
		return 0, nil
	}
	sizes := []int{0}
	n, err := t.dev.Read([][]byte{p}, sizes, 0)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, nil
	}
	return sizes[0], nil
}

func (t *TUNDevice) Write(p []byte) (int, error) {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	if _, err := t.dev.Write([][]byte{p}, 0); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Wintun's blocking receive is released by Close, which is what vpn.go calls
// immediately after SetReadDeadline. A separate deadline timer is not needed.
func (t *TUNDevice) SetReadDeadline(deadline time.Time) error { return nil }

func (t *TUNDevice) Close() error {
	var closeErr error
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closed = true
		t.deleteRoutesLocked()
		t.mu.Unlock()
		removeIPv6BlockRule()
		closeErr = t.dev.Close()
	})
	return closeErr
}

func (t *TUNDevice) SetDeferRoutes(deferRoutes bool) {
	t.mu.Lock()
	t.deferRoutes = deferRoutes
	t.mu.Unlock()
}

func (t *TUNDevice) SetServerBypassIP(ip net.IP) {
	t.mu.Lock()
	t.addBypassIPLocked(ip)
	t.mu.Unlock()
}

func (t *TUNDevice) SetServerBypassIP6(ip net.IP) {
	t.SetServerBypassIP(ip)
}

func (t *TUNDevice) SetServerBypassIPs(ips []net.IP) {
	t.mu.Lock()
	for _, ip := range ips {
		t.addBypassIPLocked(ip)
	}
	t.mu.Unlock()
}

func (t *TUNDevice) addBypassIPLocked(ip net.IP) {
	if ip == nil {
		return
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return
	}
	addr = addr.Unmap()
	for _, existing := range t.bypassIPs {
		if eb, ok := netip.AddrFromSlice(existing); ok && eb.Unmap() == addr {
			return
		}
	}
	t.bypassIPs = append(t.bypassIPs, append(net.IP(nil), ip...))
}

func (t *TUNDevice) SetBypassUnroutableFunc(fn func(net.IP, bool)) {
	t.mu.Lock()
	t.bypassCb = fn
	t.mu.Unlock()
}

func (t *TUNDevice) HasPhysicalRoute(ip net.IP) (bool, bool) {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false, false
	}
	addr = addr.Unmap()
	t.mu.Lock()
	defer t.mu.Unlock()
	_, found, err := t.bestPhysicalRouteLocked(addr)
	if err != nil {
		return false, false
	}
	return found, true
}

func (t *TUNDevice) SetIPv6Policy(p IPv6Policy) {
	t.mu.Lock()
	t.ipv6Policy = p
	t.mu.Unlock()
}

func (t *TUNDevice) SetIPv6Routes(s IPv6RouteSpec) {
	t.mu.Lock()
	t.ipv6Routes = s
	t.mu.Unlock()
}

func (t *TUNDevice) SetIPv6BlockAllow([]net.IP) {}

func (t *TUNDevice) SetIPv6BlockAllowList(IPv6AllowList) {}

// ApplyIPv6LeakBlock installs a host firewall block for outbound IPv6. The
// Linux implementation uses an nftables table; Windows has no route-level
// blackhole primitive that can be scoped as cleanly, so the firewall is the
// equivalent kill-switch for the lifetime of the tunnel.
func (t *TUNDevice) ApplyIPv6LeakBlock() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.wantsIPv6Block() || t.v6Blocked {
		return
	}
	_ = deleteIPv6BlockRule()
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+ipv6LeakRuleName, "dir=out", "action=block", "protocol=any",
		"remoteip=::/1,8000::/1", "enable=yes", "profile=any")
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Warn("IPv6 leak block: failed to install Windows Firewall rule: %v (%s)", err, string(out))
		return
	}
	t.v6Blocked = true
	log.Info("IPv6 leak block active (Windows Firewall, outbound IPv6 blocked)")
}

func (t *TUNDevice) RemoveIPv6LeakBlock() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.v6Blocked {
		return
	}
	if err := deleteIPv6BlockRule(); err != nil {
		log.Warn("IPv6 leak block: failed to remove Windows Firewall rule: %v", err)
		return
	}
	t.v6Blocked = false
}

func deleteIPv6BlockRule() error {
	cmd := exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+ipv6LeakRuleName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, string(out))
	}
	return nil
}

func removeIPv6BlockRule() {
	_ = deleteIPv6BlockRule()
}

func (t *TUNDevice) EnableDualStack(clientIP6, serverIP6 net.IP) error {
	if _, _, _, err := dualStackAddrPlan(clientIP6, serverIP6); err != nil {
		return err
	}
	c6, _ := netip.AddrFromSlice(clientIP6.To16())
	addr6 := netip.PrefixFrom(c6.Unmap(), 128)
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.setIPAddresses(windows.AF_INET6, []netip.Prefix{addr6}); err != nil {
		return fmt.Errorf("set IPv6 address: %w", err)
	}
	if err := t.configureIPInterfaceLocked(windows.AF_INET6); err != nil {
		return err
	}
	cidrs, err := t.ipv6Routes.CIDRs()
	if err != nil {
		return err
	}
	var installed []netip.Prefix
	for _, cidr := range cidrs {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil || !prefix.Addr().Is6() {
			continue
		}
		prefix = prefix.Masked()
		if err := t.luid.AddRoute(prefix, netip.IPv6Unspecified(), 0); err != nil &&
			!errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
			for _, added := range installed {
				_ = t.luid.DeleteRoute(added, netip.IPv6Unspecified())
			}
			return fmt.Errorf("install IPv6 route %s: %w", prefix, err)
		}
		installed = append(installed, prefix)
	}
	t.localIP6 = append(net.IP(nil), clientIP6...)
	t.remoteIP6 = append(net.IP(nil), serverIP6...)
	t.routes6 = cidrs
	t.installedV6 = installed
	t.v6Enabled = true
	if t.v6Blocked {
		if err := deleteIPv6BlockRule(); err == nil {
			t.v6Blocked = false
		}
	}
	log.Info("Wintun %s dual-stack enabled: local=%s peer=%s routes=%s", t.name, clientIP6, serverIP6, cidrs)
	return nil
}

func (t *TUNDevice) DisableIPv6() {
	t.mu.Lock()
	if t.v6Enabled {
		for _, prefix := range t.installedV6 {
			_ = t.luid.DeleteRoute(prefix, netip.IPv6Unspecified())
		}
		t.installedV6 = nil
		t.routes6 = nil
		_ = t.luid.SetIPAddressesForFamily(windows.AF_INET6, nil)
		t.v6Enabled = false
		t.localIP6 = nil
		t.remoteIP6 = nil
	}
	t.mu.Unlock()
	t.ApplyIPv6LeakBlock()
}

func (t *TUNDevice) SetMTU(mtu int) error {
	if mtu <= 0 {
		return fmt.Errorf("invalid MTU: %d", mtu)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
		if ipif, err := t.luid.IPInterface(family); err == nil {
			ipif.NLMTU = uint32(mtu)
			if err := ipif.Set(); err != nil {
				log.Warn("SetMTU: failed to set NLMTU for family %d: %v", family, err)
			}
		}
	}
	if forced, ok := t.dev.(interface{ ForceMTU(int) }); ok {
		forced.ForceMTU(mtu)
	}
	atomic.StoreInt32(&t.atomicMTU, int32(mtu))
	log.Info("Wintun device %s MTU set to %d", t.name, mtu)
	return nil
}

func (t *TUNDevice) Configure(localIP, remoteIP net.IP, routes []string) error {
	local4 := localIP.To4()
	if local4 == nil {
		return fmt.Errorf("Windows TUN requires an IPv4 local address, got %v", localIP)
	}
	t.mu.Lock()
	t.localIP = append(net.IP(nil), local4...)
	t.remoteIP = append(net.IP(nil), remoteIP...)
	t.routes = append([]string(nil), routes...)
	addr, _ := netip.AddrFromSlice(local4)
	if err := t.setIPAddresses(windows.AF_INET, []netip.Prefix{netip.PrefixFrom(addr, 32)}); err != nil {
		t.mu.Unlock()
		return fmt.Errorf("set IPv4 address: %w", err)
	}
	if err := t.configureIPInterfaceLocked(windows.AF_INET); err != nil {
		t.mu.Unlock()
		return err
	}
	deferRoutes := t.deferRoutes
	t.mu.Unlock()
	if !deferRoutes {
		t.InstallRoutes()
	}
	log.Info("Wintun %s configured: local=%s remote=%s routes=%v", t.name, local4, remoteIP, routes)
	return nil
}

func (t *TUNDevice) configureIPInterfaceLocked(family winipcfg.AddressFamily) error {
	ipif, err := t.luid.IPInterface(family)
	if err != nil {
		return fmt.Errorf("get IP interface: %w", err)
	}
	ipif.UseAutomaticMetric = false
	ipif.Metric = 0
	ipif.NLMTU = uint32(t.MTU())
	ipif.RouterDiscoveryBehavior = winipcfg.RouterDiscoveryDisabled
	ipif.DadTransmits = 0
	ipif.ManagedAddressConfigurationSupported = false
	ipif.OtherStatefulConfigurationSupported = false
	ipif.DisableDefaultRoutes = false
	if err := ipif.Set(); err != nil {
		return fmt.Errorf("set IP interface: %w", err)
	}
	return nil
}

func (t *TUNDevice) ConfigureSubnet(net.IP, *net.IPNet, *net.IPNet) error {
	return errors.New("ConfigureSubnet is a server-only API on Linux and is not supported on Windows")
}

func (t *TUNDevice) UpdatePeerIP(newRemoteIP net.IP) error {
	t.mu.Lock()
	t.remoteIP = append(net.IP(nil), newRemoteIP...)
	t.mu.Unlock()
	return nil
}

func (t *TUNDevice) UpdateLocalIP(newLocalIP net.IP) error {
	ip4 := newLocalIP.To4()
	if ip4 == nil {
		return fmt.Errorf("Windows TUN requires an IPv4 local address, got %v", newLocalIP)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.localIP.Equal(ip4) {
		return nil
	}
	addr, _ := netip.AddrFromSlice(ip4)
	if err := t.setIPAddresses(windows.AF_INET, []netip.Prefix{netip.PrefixFrom(addr, 32)}); err != nil {
		return fmt.Errorf("replace IPv4 address: %w", err)
	}
	t.localIP = append(net.IP(nil), ip4...)
	// Address replacement removes the on-link routes Windows derives from it.
	// Re-add our explicit routes so a reconnect never leaves the tunnel up
	// without its default route.
	for _, prefix := range t.installedV4 {
		_ = t.luid.AddRoute(prefix, netip.IPv4Unspecified(), 0)
	}
	return nil
}

func (t *TUNDevice) InstallRoutes() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.routesInstalled {
		return
	}
	for _, ip := range t.bypassIPs {
		t.pinBypassLocked(ip)
	}
	for _, route := range t.routes {
		normalized, err := normalizeRoute(route)
		if err != nil {
			log.Warn("TUN route %q: %v", route, err)
			continue
		}
		prefix, err := netip.ParsePrefix(normalized)
		if err != nil || !prefix.Addr().Is4() {
			continue
		}
		prefix = prefix.Masked()
		if err := t.luid.AddRoute(prefix, netip.IPv4Unspecified(), 0); err != nil {
			if !errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
				log.Warn("TUN: failed to install route %s: %v", prefix, err)
				continue
			}
		}
		t.installedV4 = append(t.installedV4, prefix)
	}
	t.routesInstalled = true
}

func (t *TUNDevice) deleteRoutesLocked() {
	for _, prefix := range t.installedV4 {
		_ = t.luid.DeleteRoute(prefix, netip.IPv4Unspecified())
	}
	t.installedV4 = nil
	for _, prefix := range t.installedV6 {
		_ = t.luid.DeleteRoute(prefix, netip.IPv6Unspecified())
	}
	t.installedV6 = nil
	for _, route := range t.bypassRoutes {
		_ = route.luid.DeleteRoute(route.prefix, route.nextHop)
	}
	t.bypassRoutes = nil
	_ = t.luid.FlushRoutes(windows.AF_INET)
	_ = t.luid.FlushRoutes(windows.AF_INET6)
}

func (t *TUNDevice) EnsureServerBypass() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	for _, ip := range t.bypassIPs {
		t.pinBypassLocked(ip)
	}
}

func (t *TUNDevice) WatchServerBypass(stop <-chan struct{}) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			t.EnsureServerBypass()
		}
	}
}

func (t *TUNDevice) pinBypassLocked(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	for _, added := range t.bypassRoutes {
		if added.prefix.Addr() == addr {
			return true
		}
	}
	prefix := netip.PrefixFrom(addr, addr.BitLen())
	route, found, err := t.bestPhysicalRouteLocked(addr)
	if err != nil || !found {
		log.Debug("TUN bypass: no physical route to %s", addr)
		if t.bypassCb != nil {
			t.bypassCb(ip, true)
		}
		return false
	}
	if table, err := winipcfg.GetIPForwardTable2(familyOf(addr)); err == nil {
		for _, row := range table {
			if row.InterfaceLUID == route.luid && row.DestinationPrefix.Prefix().Masked() == prefix {
				// An operator-provided host route already pins this endpoint.
				if t.bypassCb != nil {
					t.bypassCb(ip, false)
				}
				return true
			}
		}
	}
	if err := route.luid.AddRoute(prefix, route.nextHop, 0); err != nil &&
		!errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
		log.Warn("TUN bypass: failed to add host route for %s via %s: %v", addr, route.nextHop, err)
		return false
	}
	t.bypassRoutes = append(t.bypassRoutes, winBypassRoute{luid: route.luid, prefix: prefix, nextHop: route.nextHop})
	log.Debug("TUN bypass: pinned %s via physical interface LUID=%d next-hop=%s", addr, uint64(route.luid), route.nextHop)
	if t.bypassCb != nil {
		t.bypassCb(ip, false)
	}
	return true
}

type physicalRoute struct {
	luid    winipcfg.LUID
	nextHop netip.Addr
	metric  uint32
}

// bestPhysicalRouteLocked performs the Windows longest-prefix-match lookup
// while excluding our own Wintun interface. It is the equivalent of Linux's
// RouteGet plus the "not through the tunnel" guard.
func (t *TUNDevice) bestPhysicalRouteLocked(addr netip.Addr) (physicalRoute, bool, error) {
	family := familyOf(addr)
	routes, err := winipcfg.GetIPForwardTable2(family)
	if err != nil {
		return physicalRoute{}, false, err
	}
	ifaces, err := winipcfg.GetIPInterfaceTable(family)
	if err != nil {
		return physicalRoute{}, false, err
	}
	metrics := make(map[winipcfg.LUID]uint32, len(ifaces))
	for _, iface := range ifaces {
		metrics[iface.InterfaceLUID] = iface.Metric
	}
	bestLen := -1
	bestCost := ^uint32(0)
	var best physicalRoute
	found := false
	for _, row := range routes {
		if row.InterfaceLUID == t.luid || row.Loopback {
			continue
		}
		prefix := row.DestinationPrefix.Prefix()
		if !prefix.IsValid() || !prefix.Contains(addr) {
			continue
		}
		cost := row.Metric + metrics[row.InterfaceLUID]
		bits := prefix.Bits()
		if !found || bits > bestLen || (bits == bestLen && cost < bestCost) {
			bestLen = bits
			bestCost = cost
			best = physicalRoute{luid: row.InterfaceLUID, nextHop: row.NextHop.Addr().Unmap(), metric: cost}
			found = true
		}
	}
	if !found {
		return physicalRoute{}, false, nil
	}
	if !best.nextHop.IsValid() {
		if addr.Is4() {
			best.nextHop = netip.IPv4Unspecified()
		} else {
			best.nextHop = netip.IPv6Unspecified()
		}
	}
	return best, true, nil
}

func familyOf(addr netip.Addr) winipcfg.AddressFamily {
	if addr.Is4() {
		return windows.AF_INET
	}
	return windows.AF_INET6
}

// The host-managed fd path is Android/macOS-only. It stays present so shared
// call sites compile, but fails closed if anything tries to use it on Windows.
func CreateTUNFromFd(fd int, name string, mtu int) (*TUNDevice, error) {
	return nil, fmt.Errorf("host-supplied TUN descriptors are not supported on Windows (fd=%d)", fd)
}

func (t *TUNDevice) ConfigureFromFd(localIP, remoteIP net.IP) error {
	t.localIP = append(net.IP(nil), localIP...)
	t.remoteIP = append(net.IP(nil), remoteIP...)
	return nil
}

// The fd protector belongs to Android's VpnService. Windows pins server
// bypass routes instead and never calls this with a non-empty path.
func InitAndroidProtector(string) error { return nil }
