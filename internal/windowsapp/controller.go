package windowsapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/tiredvpn/tiredvpn/internal/client"
	"github.com/tiredvpn/tiredvpn/internal/log"
)

const (
	statusDisconnected = "disconnected"
	statusConnecting   = "connecting"
	statusConnected    = "connected"
	statusStopping     = "stopping"
	statusError        = "error"
)

type persistentState struct {
	Version           int             `json:"version"`
	Profiles          []storedProfile `json:"profiles"`
	SelectedProfileID string          `json:"selectedProfileId"`
	Settings          Settings        `json:"settings"`
	SystemProxyBackup *ProxyBackup    `json:"systemProxyBackup,omitempty"`
	SystemProxyPort   int             `json:"systemProxyPort,omitempty"`
}

type runState struct {
	id        int64
	profile   Profile
	mode      string
	cfg       *client.Config
	cancel    context.CancelFunc
	done      chan struct{}
	startedAt time.Time
	stopping  bool
	status    string
	errMsg    string
	exitIP    string
	exitIPAt  time.Time
	probeErr  string

	metricsAddr string
	localPort   int

	uploadBytes       int64
	downloadBytes     int64
	uploadRate        int64
	downloadRate      int64
	activeConnections int64
	totalConnections  int64
	failedConnections int64
	uptime            int64
	currentStrategyID string
	currentStrategy   string
	strategyMetrics   []StrategyMetric
	coreVersion       string

	prevUp     int64
	prevDown   int64
	prevSample time.Time

	probeAttempted bool
}

type Controller struct {
	mu         sync.Mutex
	dataDir    string
	appVersion string
	settings   Settings
	profiles   []Profile
	selectedID string
	logs       *LogSink
	run        *runState
	runSeq     int64
	lastError  string
	lastMode   string

	proxyBackup *ProxyBackup
	proxyPort   int

	closed bool
}

// NewController loads the saved profiles/settings and installs the log sink.
// dataDir is normally %APPDATA%\TiredVPN; tests pass a temporary directory.
func NewController(dataDir, appVersion string) (*Controller, error) {
	if dataDir == "" {
		if env := os.Getenv("TIREDVPN_CONFIG_DIR"); env != "" {
			dataDir = env
		} else {
			var candidates []string
			if base, err := os.UserConfigDir(); err == nil {
				candidates = append(candidates, filepath.Join(base, "TiredVPN"))
			}
			if base, err := os.UserCacheDir(); err == nil {
				candidates = append(candidates, filepath.Join(base, "TiredVPN"))
			}
			candidates = append(candidates, filepath.Join(os.TempDir(), "TiredVPN"))
			for _, candidate := range candidates {
				if err := os.MkdirAll(candidate, 0o755); err == nil {
					dataDir = candidate
					break
				}
			}
			if dataDir == "" {
				return nil, fmt.Errorf("无法创建配置目录（已尝试 %s）", strings.Join(candidates, "、"))
			}
		}
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建配置目录: %w", err)
	}
	sink, err := newLogSink(dataDir, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("初始化日志: %w", err)
	}
	c := &Controller{
		dataDir:    dataDir,
		appVersion: appVersion,
		settings:   defaultSettings(),
		logs:       sink,
		lastMode:   "proxy",
	}
	log.SetColor(false)
	log.SetOutput(sink)
	log.SetDedupWindow(5 * time.Second)
	if err := c.load(); err != nil {
		sink.Close()
		return nil, err
	}
	log.SetDebug(c.settings.DebugLogs)
	sink.Add("info", "TiredVPN 桌面端 %s 已启动（核心 %s）", appVersion, client.Version)
	c.cleanupStaleSystemProxy()
	if c.settings.LaunchAtLogin {
		if err := setAutoStart(true); err != nil {
			sink.Add("warn", "刷新开机启动项失败：%v", err)
		}
	}
	return c, nil
}

func (c *Controller) configPath() string {
	return filepath.Join(c.dataDir, "config.json")
}

func (c *Controller) load() error {
	path := c.configPath()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c.saveLocked()
	}
	if err != nil {
		return fmt.Errorf("读取配置: %w", err)
	}
	var st persistentState
	if err := json.Unmarshal(data, &st); err != nil {
		corrupt := path + ".corrupt-" + time.Now().Format("20060102-150405")
		_ = os.Rename(path, corrupt)
		c.logs.Add("error", "配置文件无法解析，已备份为 %s，将使用默认设置", filepath.Base(corrupt))
		c.settings = defaultSettings()
		c.profiles = nil
		c.selectedID = ""
		return c.saveLocked()
	}
	c.settings = normalizeSettings(st.Settings)
	if err := validateSettings(c.settings); err != nil {
		c.logs.Add("warn", "配置中的设置无效（%v），已回退为默认设置", err)
		c.settings = defaultSettings()
	}
	c.selectedID = st.SelectedProfileID
	c.proxyBackup = st.SystemProxyBackup
	c.proxyPort = st.SystemProxyPort
	for _, sp := range st.Profiles {
		secret, err := unprotectSecret(sp.SecretEnc)
		if err != nil {
			c.logs.Add("warn", "配置 %q 的密钥无法用当前 Windows 用户解密：%v", sp.Name, err)
		}
		c.profiles = append(c.profiles, Profile{
			ID:             sp.ID,
			Name:           sp.Name,
			Server:         sp.Server,
			Secret:         secret,
			SecretSet:      secret != "",
			CoverHost:      sp.CoverHost,
			SNI:            append([]string(nil), sp.SNI...),
			Strategy:       sp.Strategy,
			Fallback:       sp.Fallback,
			QUIC:           sp.QUIC,
			PreferIPv6:     sp.PreferIPv6,
			FallbackV4:     sp.FallbackV4,
			RTT:            sp.RTT,
			TLSFingerprint: sp.TLSFingerprint,
			CreatedAt:      sp.CreatedAt,
			UpdatedAt:      sp.UpdatedAt,
		})
	}
	if c.selectedID == "" || c.findProfileIndexLocked(c.selectedID) < 0 {
		if len(c.profiles) > 0 {
			c.selectedID = c.profiles[0].ID
		} else {
			c.selectedID = ""
		}
	}
	return nil
}

func (c *Controller) saveLocked() error {
	st := persistentState{
		Version:           1,
		SelectedProfileID: c.selectedID,
		Settings:          c.settings,
		SystemProxyBackup: c.proxyBackup,
		SystemProxyPort:   c.proxyPort,
	}
	for _, p := range c.profiles {
		enc, err := protectSecret(p.Secret)
		if err != nil {
			return fmt.Errorf("加密配置 %q 的密钥: %w", p.Name, err)
		}
		st.Profiles = append(st.Profiles, storedProfile{
			ID:             p.ID,
			Name:           p.Name,
			Server:         p.Server,
			SecretEnc:      enc,
			CoverHost:      p.CoverHost,
			SNI:            append([]string(nil), p.SNI...),
			Strategy:       p.Strategy,
			Fallback:       p.Fallback,
			QUIC:           p.QUIC,
			PreferIPv6:     p.PreferIPv6,
			FallbackV4:     p.FallbackV4,
			RTT:            p.RTT,
			TLSFingerprint: p.TLSFingerprint,
			CreatedAt:      p.CreatedAt,
			UpdatedAt:      p.UpdatedAt,
		})
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.configPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("写入配置: %w", err)
	}
	if err := os.Rename(tmp, c.configPath()); err != nil {
		return fmt.Errorf("保存配置: %w", err)
	}
	return nil
}

func (c *Controller) cleanupStaleSystemProxy() {
	if c.proxyBackup == nil {
		return
	}
	backup, port := c.proxyBackup, c.proxyPort
	c.proxyBackup = nil
	c.proxyPort = 0
	if port > 0 && systemProxyIsOurs(port) {
		if err := restoreSystemProxyBackup(backup); err != nil {
			c.logs.Add("warn", "启动时恢复上次的系统代理设置失败：%v", err)
		} else {
			c.logs.Add("info", "已恢复上次异常退出留下的系统代理设置")
		}
	}
	c.mu.Lock()
	_ = c.saveLocked()
	c.mu.Unlock()
}

func (c *Controller) findProfileIndexLocked(id string) int {
	for i := range c.profiles {
		if c.profiles[i].ID == id {
			return i
		}
	}
	return -1
}

func publicProfile(p Profile) Profile {
	p.Secret = ""
	p.SecretSet = p.SecretSet || p.Secret != ""
	return p
}

func (c *Controller) GetState() RuntimeState {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := RuntimeState{
		AppVersion:         c.appVersion,
		CoreVersion:        client.Version,
		RunningAsAdmin:     isElevated(),
		TunAvailable:       tunDLLAvailable(),
		Status:             statusDisconnected,
		Mode:               c.lastMode,
		LocalPort:          c.settings.LocalPort,
		LocalSocksURL:      fmt.Sprintf("socks5://127.0.0.1:%d", c.settings.LocalPort),
		LocalHTTPURL:       fmt.Sprintf("http://127.0.0.1:%d", c.settings.LocalPort),
		SystemProxyEnabled: c.settings.AutoSystemProxy,
		SystemProxyActive:  c.proxyBackup != nil,
		SelectedProfileID:  c.selectedID,
		Settings:           c.settings,
		LogCount:           c.logs.Count(),
		DataDir:            c.dataDir,
	}
	for _, p := range c.profiles {
		st.Profiles = append(st.Profiles, publicProfile(p))
	}
	if st.Profiles == nil {
		st.Profiles = []Profile{}
	}
	if st.SelectedProfileID == "" && len(st.Profiles) > 0 {
		st.SelectedProfileID = st.Profiles[0].ID
	}
	if r := c.run; r != nil {
		st.Running = true
		st.Status = r.status
		st.Mode = r.mode
		st.ProfileID = r.profile.ID
		st.ProfileName = r.profile.Name
		st.Server = r.profile.Server
		st.Connected = r.status == statusConnected
		st.UptimeSeconds = r.uptime
		if st.UptimeSeconds == 0 && st.Connected {
			st.UptimeSeconds = int64(time.Since(r.startedAt).Seconds())
		}
		st.UploadBytes = r.uploadBytes
		st.DownloadBytes = r.downloadBytes
		st.UploadRate = r.uploadRate
		st.DownloadRate = r.downloadRate
		st.ActiveConnections = r.activeConnections
		st.TotalConnections = r.totalConnections
		st.FailedConnections = r.failedConnections
		st.StrategyID = r.currentStrategyID
		st.StrategyName = r.currentStrategy
		st.ExitIP = r.exitIP
		st.LastProbeError = r.probeErr
		st.StrategyMetrics = append([]StrategyMetric(nil), r.strategyMetrics...)
		if r.coreVersion != "" {
			st.CoreVersion = r.coreVersion
		}
		if r.status == statusError {
			st.LastError = r.errMsg
		}
		st.LocalPort = r.localPort
		st.LocalSocksURL = fmt.Sprintf("socks5://127.0.0.1:%d", r.localPort)
		st.LocalHTTPURL = fmt.Sprintf("http://127.0.0.1:%d", r.localPort)
	} else {
		if c.lastError != "" {
			st.Status = statusError
			st.LastError = c.lastError
		}
		if i := c.findProfileIndexLocked(c.selectedID); i >= 0 {
			p := c.profiles[i]
			st.ProfileID = p.ID
			st.ProfileName = p.Name
			st.Server = p.Server
		}
	}
	if st.StrategyMetrics == nil {
		st.StrategyMetrics = []StrategyMetric{}
	}
	return st
}

func (c *Controller) GetLogs() []LogEntry {
	return c.logs.Entries()
}

func (c *Controller) DataDir() string { return c.dataDir }

func (c *Controller) ClearLogs() {
	c.logs.Clear()
}

func (c *Controller) AddProfile(input ProfileInput) (Profile, error) {
	in, err := normalizeProfileInput(input, true)
	if err != nil {
		return Profile{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	p := profileFromInput(uuid.NewString(), in, nil)
	c.profiles = append(c.profiles, p)
	if c.selectedID == "" {
		c.selectedID = p.ID
	}
	if err := c.saveLocked(); err != nil {
		c.profiles = c.profiles[:len(c.profiles)-1]
		return Profile{}, err
	}
	return publicProfile(p), nil
}

func (c *Controller) UpdateProfile(id string, input ProfileInput) (Profile, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.findProfileIndexLocked(id)
	if i < 0 {
		return Profile{}, errors.New("找不到该配置")
	}
	in, err := normalizeProfileInput(input, false)
	if err != nil {
		return Profile{}, err
	}
	old := c.profiles[i]
	if in.Secret == "" && old.Secret == "" {
		return Profile{}, errors.New("请填写共享密钥（secret）")
	}
	updated := profileFromInput(id, in, &old)
	c.profiles[i] = updated
	if err := c.saveLocked(); err != nil {
		c.profiles[i] = old
		return Profile{}, err
	}
	if c.run != nil && c.run.profile.ID == id {
		c.logs.Add("info", "配置 %q 已更新；新设置将在下次连接时生效", updated.Name)
	}
	return publicProfile(updated), nil
}

func (c *Controller) DeleteProfile(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.run != nil && c.run.profile.ID == id {
		return errors.New("请先断开连接，再删除当前正在使用的配置")
	}
	i := c.findProfileIndexLocked(id)
	if i < 0 {
		return errors.New("找不到该配置")
	}
	removed := c.profiles[i]
	c.profiles = append(c.profiles[:i], c.profiles[i+1:]...)
	if c.selectedID == id {
		c.selectedID = ""
		if len(c.profiles) > 0 {
			c.selectedID = c.profiles[0].ID
		}
	}
	if err := c.saveLocked(); err != nil {
		c.profiles = append(c.profiles[:i], append([]Profile{removed}, c.profiles[i:]...)...)
		c.selectedID = id
		return err
	}
	c.logs.Add("info", "已删除配置 %q", removed.Name)
	return nil
}

func (c *Controller) SelectProfile(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.run != nil && c.run.profile.ID != id {
		return errors.New("请先断开连接，再切换配置")
	}
	if c.findProfileIndexLocked(id) < 0 {
		return errors.New("找不到该配置")
	}
	c.selectedID = id
	return c.saveLocked()
}

func (c *Controller) ImportConnectionURL(raw string) (Profile, error) {
	in, err := parseConnectionURL(raw)
	if err != nil {
		return Profile{}, err
	}
	return c.AddProfile(in)
}

func (c *Controller) ExportConnectionURL(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.findProfileIndexLocked(id)
	if i < 0 {
		return "", errors.New("找不到该配置")
	}
	p := c.profiles[i]
	if p.Secret == "" {
		return "", errors.New("该配置没有密钥")
	}
	q := url.Values{}
	q.Set("secret", p.Secret)
	q.Set("strategy", p.Strategy)
	q.Set("quic", fmt.Sprintf("%t", p.QUIC))
	q.Set("cover", p.CoverHost)
	if len(p.SNI) > 0 {
		q.Set("sni", strings.Join(p.SNI, ","))
	}
	q.Set("rtt", fmt.Sprintf("%t", p.RTT))
	q.Set("fallback", fmt.Sprintf("%t", p.Fallback))
	q.Set("preferIpv6", fmt.Sprintf("%t", p.PreferIPv6))
	q.Set("fallbackV4", fmt.Sprintf("%t", p.FallbackV4))
	if p.TLSFingerprint != "" {
		q.Set("tlsFingerprint", p.TLSFingerprint)
	}
	return "tired://" + p.Server + "?" + q.Encode(), nil
}

func (c *Controller) SetSystemProxyEnabled(enabled bool) error {
	c.mu.Lock()
	c.settings.AutoSystemProxy = enabled
	r := c.run
	if enabled {
		if err := c.saveLocked(); err != nil {
			c.settings.AutoSystemProxy = !enabled
			c.mu.Unlock()
			return err
		}
		c.mu.Unlock()
		if r != nil && r.status != statusStopping {
			if err := c.enableSystemProxyFor(r); err != nil {
				c.mu.Lock()
				c.settings.AutoSystemProxy = false
				_ = c.saveLocked()
				c.mu.Unlock()
				return err
			}
		}
		return nil
	}
	if err := c.saveLocked(); err != nil {
		c.settings.AutoSystemProxy = true
		c.mu.Unlock()
		return err
	}
	c.mu.Unlock()
	c.disableSystemProxy()
	return nil
}

func (c *Controller) SetTunMode(enabled bool) error {
	c.mu.Lock()
	next := c.settings
	c.mu.Unlock()
	next.TunMode = enabled
	_, err := c.UpdateSettings(next)
	return err
}

func settingsNeedRestart(a, b Settings) bool {
	return a.LocalPort != b.LocalPort ||
		a.AllowLan != b.AllowLan ||
		a.TunMode != b.TunMode ||
		a.TunIPv6 != b.TunIPv6 ||
		a.TunMTU != b.TunMTU ||
		a.AutoMTU != b.AutoMTU ||
		a.ReprobeMinutes != b.ReprobeMinutes
}

func (c *Controller) UpdateSettings(next Settings) (Settings, error) {
	next = normalizeSettings(next)
	if err := validateSettings(next); err != nil {
		return c.GetState().Settings, err
	}
	c.mu.Lock()
	cur := c.settings
	if c.run != nil && settingsNeedRestart(cur, next) {
		c.mu.Unlock()
		return cur, errors.New("请先断开连接，再修改端口、TUN 或 TUN 相关设置")
	}
	if next.TunMode && !cur.TunMode {
		if !tunDLLAvailable() {
			c.mu.Unlock()
			return cur, errors.New("缺少 wintun.dll，无法启用 TUN 模式")
		}
		if !isElevated() {
			c.mu.Unlock()
			return cur, errors.New("TUN 模式需要管理员权限，请退出后右键“以管理员身份运行”")
		}
	}
	autoProxyChanged := next.AutoSystemProxy != cur.AutoSystemProxy
	debugChanged := next.DebugLogs != cur.DebugLogs
	launchChanged := next.LaunchAtLogin != cur.LaunchAtLogin
	c.settings = next
	c.mu.Unlock()

	if launchChanged {
		if err := setAutoStart(next.LaunchAtLogin); err != nil {
			c.mu.Lock()
			c.settings = cur
			c.mu.Unlock()
			return cur, err
		}
	}
	if debugChanged {
		log.SetDebug(next.DebugLogs)
	}
	if autoProxyChanged {
		if next.AutoSystemProxy {
			if r := c.currentRun(); r != nil {
				if err := c.enableSystemProxyFor(r); err != nil {
					c.mu.Lock()
					c.settings.AutoSystemProxy = false
					_ = c.saveLocked()
					c.mu.Unlock()
					return next, err
				}
			}
		} else {
			c.disableSystemProxy()
		}
	}
	c.mu.Lock()
	err := c.saveLocked()
	c.mu.Unlock()
	if err != nil {
		return cur, err
	}
	return next, nil
}

func (c *Controller) currentRun() *runState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.run
}

func (c *Controller) Start(profileID string) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errors.New("应用正在退出")
	}
	if c.run != nil {
		c.mu.Unlock()
		return errors.New("已经连接或正在连接")
	}
	pid := profileID
	if pid == "" {
		pid = c.selectedID
	}
	i := c.findProfileIndexLocked(pid)
	if i < 0 {
		c.mu.Unlock()
		return errors.New("还没有配置：请先在“配置”页添加服务器，或导入连接链接")
	}
	prof := c.profiles[i]
	if prof.Secret == "" {
		c.mu.Unlock()
		return errors.New("当前配置没有密钥，请编辑配置并重新填写")
	}
	settings := c.settings
	selectionChanged := c.selectedID != pid
	c.selectedID = pid
	mode := "proxy"
	if settings.TunMode {
		mode = "tun"
	}
	if settings.TunMode {
		if !tunDLLAvailable() {
			c.mu.Unlock()
			return errors.New("缺少 wintun.dll，无法启用 TUN 模式")
		}
		if !isElevated() {
			c.mu.Unlock()
			return errors.New("TUN 模式需要管理员权限，请退出后右键“以管理员身份运行”")
		}
	}
	listenAddr := fmt.Sprintf("127.0.0.1:%d", settings.LocalPort)
	if settings.AllowLan {
		listenAddr = fmt.Sprintf("0.0.0.0:%d", settings.LocalPort)
	}
	if err := checkPortAvailable(listenAddr); err != nil {
		c.mu.Unlock()
		return fmt.Errorf("本地端口 %d 已被占用（如果旧 WSL 客户端仍在运行，请先停止它，或在设置中更换本地端口）", settings.LocalPort)
	}
	metricsAddr, err := pickLocalAddr()
	if err != nil {
		c.mu.Unlock()
		return fmt.Errorf("分配本地监控端口失败: %w", err)
	}
	cfg := buildClientConfig(prof, settings, listenAddr, metricsAddr)
	ctx, cancel := context.WithCancel(context.Background())
	c.runSeq++
	r := &runState{
		id:          c.runSeq,
		profile:     prof,
		mode:        mode,
		cfg:         cfg,
		cancel:      cancel,
		done:        make(chan struct{}),
		startedAt:   time.Now(),
		status:      statusConnecting,
		metricsAddr: metricsAddr,
		localPort:   settings.LocalPort,
	}
	c.run = r
	c.lastError = ""
	c.lastMode = mode
	if selectionChanged {
		_ = c.saveLocked()
	}
	c.mu.Unlock()

	c.logs.Add("info", "正在连接 %q — %s（%s 模式，策略 %s）", prof.Name, prof.Server, mode, prof.Strategy)
	go c.runClient(ctx, cancel, r, cfg)
	go c.metricsLoop(ctx, r)
	go c.probeLoop(ctx, r)
	return nil
}

func buildClientConfig(p Profile, s Settings, listenAddr, metricsAddr string) *client.Config {
	strategy := p.Strategy
	if strategy == "" || strategy == "auto" {
		strategy = ""
	}
	return &client.Config{
		ListenAddr:           listenAddr,
		HTTPListenAddr:       "",
		ServerAddr:           p.Server,
		Secret:               p.Secret,
		CoverHost:            p.CoverHost,
		StrategyName:         strategy,
		Debug:                s.DebugLogs,
		PreferIPv6:           p.PreferIPv6,
		FallbackToV4:         p.FallbackV4,
		TunMode:              s.TunMode,
		TunName:              DefaultTunName,
		TunIP:                "10.8.0.2",
		TunPeerIP:            "10.8.0.1",
		TunMTU:               s.TunMTU,
		TunRoutes:            DefaultTunRoute,
		AutoMTU:              s.AutoMTU,
		TunIPv6Policy:        s.TunIPv6,
		EnableFallback:       p.Fallback,
		QUICEnabled:          p.QUIC,
		REALITYRequireDataV2: true,
		REALITYSNIs:          append([]string(nil), p.SNI...),
		RTTMaskingEnabled:    p.RTT,
		TLSFingerprint:       p.TLSFingerprint,
		APIAddr:              metricsAddr,
		ReprobeInterval:      time.Duration(s.ReprobeMinutes) * time.Minute,
	}
}

func checkPortAvailable(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return ln.Close()
}

func pickLocalAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr, nil
}

func (c *Controller) runClient(ctx context.Context, cancel context.CancelFunc, r *runState, cfg *client.Config) {
	err := client.RunWithContext(ctx, cfg)
	// Unblock RunWithContext's context watcher even on an early return.
	cancel()
	c.handleExit(r, err)
}

func (c *Controller) handleExit(r *runState, err error) {
	c.mu.Lock()
	if c.run != r {
		c.mu.Unlock()
		close(r.done)
		return
	}
	stopping := r.stopping
	if err != nil && !stopping {
		msg := strings.TrimSpace(err.Error())
		if len(msg) > 500 {
			msg = msg[:500] + "…"
		}
		r.status = statusError
		r.errMsg = msg
		c.lastError = msg
		c.logs.Add("error", "核心已退出：%s", msg)
	} else if stopping {
		c.lastError = ""
		c.logs.Add("info", "连接已断开")
	} else {
		c.lastError = ""
	}
	c.mu.Unlock()

	c.disableSystemProxy()

	c.mu.Lock()
	if c.run == r {
		c.run = nil
	}
	c.mu.Unlock()
	close(r.done)
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	r := c.run
	if r == nil {
		c.mu.Unlock()
		c.disableSystemProxy()
		return nil
	}
	r.stopping = true
	r.status = statusStopping
	cancel := r.cancel
	done := r.done
	c.mu.Unlock()

	cancel()
	c.disableSystemProxy()
	select {
	case <-done:
		return nil
	case <-time.After(15 * time.Second):
		c.logs.Add("warn", "停止连接超时（15 秒），核心仍在收尾")
		return errors.New("停止连接超时，请稍后重试；若反复出现请结束进程后重新启动")
	}
}

// Shutdown restores the system proxy and stops the core. The Wails host calls
// this from its before-close hook so closing the window never leaves a stale
// proxy configuration behind.
func (c *Controller) Shutdown() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()
	_ = c.Stop()
	c.disableSystemProxy()
	c.logs.Add("info", "TiredVPN 桌面端已退出")
	c.logs.Close()
}

func (c *Controller) enableSystemProxyFor(r *runState) error {
	c.mu.Lock()
	if c.run != r || c.proxyBackup != nil {
		c.mu.Unlock()
		return nil
	}
	backup, err := captureSystemProxyBackup()
	if err != nil {
		c.mu.Unlock()
		return err
	}
	c.proxyBackup = backup
	c.proxyPort = r.localPort
	if err := c.saveLocked(); err != nil {
		c.proxyBackup = nil
		c.proxyPort = 0
		c.mu.Unlock()
		return err
	}
	port := r.localPort
	c.mu.Unlock()

	if err := applySystemProxy(port); err != nil {
		c.mu.Lock()
		c.proxyBackup = nil
		c.proxyPort = 0
		_ = c.saveLocked()
		c.mu.Unlock()
		_ = restoreSystemProxyBackup(backup)
		return err
	}
	c.logs.Add("info", "系统代理已指向 127.0.0.1:%d", port)
	return nil
}

func (c *Controller) disableSystemProxy() {
	c.mu.Lock()
	backup, port := c.proxyBackup, c.proxyPort
	if backup == nil {
		c.mu.Unlock()
		return
	}
	c.proxyBackup = nil
	c.proxyPort = 0
	_ = c.saveLocked()
	c.mu.Unlock()

	if systemProxyIsOurs(port) {
		if err := restoreSystemProxyBackup(backup); err != nil {
			c.logs.Add("warn", "恢复系统代理设置失败：%v", err)
			return
		}
		c.logs.Add("info", "已恢复原始系统代理设置")
	} else {
		c.logs.Add("info", "系统代理已被其他程序修改，未覆盖现有设置")
	}
}

func (c *Controller) metricsLoop(ctx context.Context, r *runState) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			snapCtx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
			snap, err := fetchMetrics(snapCtx, r.metricsAddr)
			cancel()
			if err != nil {
				continue
			}
			now := time.Now()
			c.mu.Lock()
			if c.run != r {
				c.mu.Unlock()
				return
			}
			r.uploadBytes = snap.BytesSent
			r.downloadBytes = snap.BytesReceived
			if !r.prevSample.IsZero() {
				dt := now.Sub(r.prevSample).Seconds()
				if dt > 0.05 {
					if snap.BytesSent >= r.prevUp {
						r.uploadRate = int64(float64(snap.BytesSent-r.prevUp) / dt)
					}
					if snap.BytesReceived >= r.prevDown {
						r.downloadRate = int64(float64(snap.BytesReceived-r.prevDown) / dt)
					}
				}
			}
			r.prevUp, r.prevDown, r.prevSample = snap.BytesSent, snap.BytesReceived, now
			r.activeConnections = snap.ConnectionsActive
			r.totalConnections = snap.ConnectionsTotal
			r.failedConnections = snap.ConnectionsFailed
			r.uptime = int64(snap.UptimeSeconds)
			if snap.CurrentStrategyID != "" {
				r.currentStrategyID = snap.CurrentStrategyID
				r.currentStrategy = snap.CurrentStrategyName
			}
			r.strategyMetrics = snap.Strategies
			if snap.Version != "" {
				r.coreVersion = snap.Version
			}
			if snap.LastConnect > 0 && r.status == statusConnecting && !r.stopping {
				r.status = statusConnected
				c.logs.Add("info", "隧道已建立（%s）", snap.CurrentStrategyName)
			}
			c.mu.Unlock()
		}
	}
}

func (c *Controller) probeLoop(ctx context.Context, r *runState) {
	if !waitForListener(ctx, r.localPort) {
		return
	}
	backoff := 2 * time.Second
	failures := 0
	for {
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		if c.run != r {
			c.mu.Unlock()
			return
		}
		autoProxy := c.settings.AutoSystemProxy
		c.mu.Unlock()
		if autoProxy && !r.probeAttempted {
			r.probeAttempted = true
			if err := c.enableSystemProxyFor(r); err != nil {
				c.logs.Add("warn", "自动启用系统代理失败：%v", err)
			}
		}

		probeCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		ip, err := probeExitIP(probeCtx, r.localPort)
		cancel()
		if ctx.Err() != nil {
			return
		}
		now := time.Now()
		c.mu.Lock()
		if c.run != r {
			c.mu.Unlock()
			return
		}
		if err == nil {
			wasConnected := r.status == statusConnected
			r.exitIP = ip
			r.exitIPAt = now
			r.probeErr = ""
			if !r.stopping {
				r.status = statusConnected
			}
			if !wasConnected {
				c.logs.Add("info", "出口 IP：%s", ip)
			}
			failures = 0
			backoff = 2 * time.Second
		} else {
			failures++
			r.probeErr = "出口探测失败：" + err.Error()
			if r.status == statusConnected && failures >= 3 && !r.stopping {
				r.status = statusConnecting
				c.logs.Add("warn", "出口探测连续失败，连接可能已中断，正在重试…")
			}
		}
		c.mu.Unlock()
		wait := 30 * time.Second
		if err != nil {
			wait = backoff
			if backoff < 6*time.Second {
				backoff += time.Second
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func waitForListener(ctx context.Context, port int) bool {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for {
		select {
		case <-ctx.Done():
			return false
		default:
		}
		conn, err := net.DialTimeout("tcp", addr, 250*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return true
		}
		timer := time.NewTimer(200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}
	}
}

func probeExitIP(ctx context.Context, port int) (string, error) {
	proxyURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
	transport := &http.Transport{
		Proxy:                 http.ProxyURL(proxyURL),
		DialContext:           (&net.Dialer{Timeout: 6 * time.Second}).DialContext,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 9 * time.Second,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     false,
	}
	defer transport.CloseIdleConnections()
	httpClient := &http.Client{Transport: transport, Timeout: 12 * time.Second}
	endpoints := []string{
		"https://api.ipify.org?format=json",
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
	}
	var lastErr error
	for _, endpoint := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "TiredVPN-Windows/"+client.Version)
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1024))
		_ = resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			if readErr != nil {
				lastErr = readErr
			} else {
				lastErr = fmt.Errorf("%s 返回 HTTP %d", endpoint, resp.StatusCode)
			}
			continue
		}
		if ip := parseExitIP(body); ip != "" {
			return ip, nil
		}
		lastErr = fmt.Errorf("%s 未返回可识别的 IP", endpoint)
	}
	if lastErr == nil {
		lastErr = errors.New("所有出口探测地址均失败")
	}
	return "", lastErr
}

func parseExitIP(body []byte) string {
	text := strings.TrimSpace(string(body))
	if strings.HasPrefix(text, "{") {
		var v struct {
			IP string `json:"ip"`
		}
		if json.Unmarshal(body, &v) == nil && net.ParseIP(strings.TrimSpace(v.IP)) != nil {
			return strings.TrimSpace(v.IP)
		}
	}
	if ip := net.ParseIP(text); ip != nil {
		return ip.String()
	}
	return ""
}

func (c *Controller) RefreshExitIP() (string, error) {
	c.mu.Lock()
	r := c.run
	if r == nil {
		c.mu.Unlock()
		return "", errors.New("尚未连接")
	}
	port := r.localPort
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	ip, err := probeExitIP(ctx, port)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	if c.run == r {
		r.exitIP = ip
		r.exitIPAt = time.Now()
		r.probeErr = ""
	}
	c.mu.Unlock()
	return ip, nil
}
