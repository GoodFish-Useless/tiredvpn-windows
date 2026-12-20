package windowsapp

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	AppName         = "TiredVPN for Windows"
	DefaultPort     = 10808
	DefaultCover    = "api.googleapis.com"
	DefaultTunName  = "TiredVPN"
	DefaultTunIPv6  = "dual"
	DefaultTunMTU   = 1280
	DefaultTunRoute = "0.0.0.0/0"
)

// Profile is the non-secret view of a TiredVPN endpoint. Secret is kept in
// memory for the running core and is never serialized to the webview.
type Profile struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Server         string   `json:"server"`
	Secret         string   `json:"-"`
	SecretSet      bool     `json:"secretSet"`
	CoverHost      string   `json:"coverHost"`
	SNI            []string `json:"sni"`
	Strategy       string   `json:"strategy"`
	Fallback       bool     `json:"fallback"`
	QUIC           bool     `json:"quic"`
	PreferIPv6     bool     `json:"preferIpv6"`
	FallbackV4     bool     `json:"fallbackV4"`
	RTT            bool     `json:"rtt"`
	TLSFingerprint string   `json:"tlsFingerprint"`
	CreatedAt      int64    `json:"createdAt"`
	UpdatedAt      int64    `json:"updatedAt"`
}

// ProfileInput is the editable shape accepted from the profile form. An empty
// Secret on update means "keep the stored secret".
type ProfileInput struct {
	Name           string   `json:"name"`
	Server         string   `json:"server"`
	Secret         string   `json:"secret"`
	CoverHost      string   `json:"coverHost"`
	SNI            []string `json:"sni"`
	Strategy       string   `json:"strategy"`
	Fallback       bool     `json:"fallback"`
	QUIC           bool     `json:"quic"`
	PreferIPv6     bool     `json:"preferIpv6"`
	FallbackV4     bool     `json:"fallbackV4"`
	RTT            bool     `json:"rtt"`
	TLSFingerprint string   `json:"tlsFingerprint"`
}

type Settings struct {
	LocalPort       int    `json:"localPort"`
	AllowLan        bool   `json:"allowLan"`
	AutoSystemProxy bool   `json:"autoSystemProxy"`
	TunMode         bool   `json:"tunMode"`
	AutoConnect     bool   `json:"autoConnect"`
	LaunchAtLogin   bool   `json:"launchAtLogin"`
	CloseToTray     bool   `json:"closeToTray"`
	Theme           string `json:"theme"`
	DebugLogs       bool   `json:"debugLogs"`
	TunIPv6         string `json:"tunIpv6"`
	TunMTU          int    `json:"tunMtu"`
	AutoMTU         bool   `json:"autoMtu"`
	ReprobeMinutes  int    `json:"reprobeMinutes"`
}

type LogEntry struct {
	Seq     int64  `json:"seq"`
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type StrategyMetric struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Available  bool    `json:"available"`
	Confidence float64 `json:"confidence"`
	Success    int64   `json:"success"`
	Failure    int64   `json:"failure"`
	LatencyMs  float64 `json:"latencyMs"`
	State      string  `json:"state"`
}

type RuntimeState struct {
	AppVersion        string `json:"appVersion"`
	CoreVersion       string `json:"coreVersion"`
	RunningAsAdmin    bool   `json:"runningAsAdmin"`
	TunAvailable      bool   `json:"tunAvailable"`
	Running           bool   `json:"running"`
	Status            string `json:"status"`
	Mode              string `json:"mode"`
	ProfileID         string `json:"profileId"`
	ProfileName       string `json:"profileName"`
	Server            string `json:"server"`
	StrategyID        string `json:"strategyId"`
	StrategyName      string `json:"strategyName"`
	UptimeSeconds     int64  `json:"uptimeSeconds"`
	UploadBytes       int64  `json:"uploadBytes"`
	DownloadBytes     int64  `json:"downloadBytes"`
	UploadRate        int64  `json:"uploadRate"`
	DownloadRate      int64  `json:"downloadRate"`
	ActiveConnections int64  `json:"activeConnections"`
	TotalConnections  int64  `json:"totalConnections"`
	FailedConnections int64  `json:"failedConnections"`
	ExitIP            string `json:"exitIp"`
	LastError         string `json:"lastError"`
	Connected         bool   `json:"connected"`
	LastProbeError    string `json:"lastProbeError"`

	LocalPort          int    `json:"localPort"`
	LocalSocksURL      string `json:"localSocksUrl"`
	LocalHTTPURL       string `json:"localHttpUrl"`
	SystemProxyEnabled bool   `json:"systemProxyEnabled"`
	SystemProxyActive  bool   `json:"systemProxyActive"`

	SelectedProfileID string           `json:"selectedProfileId"`
	Profiles          []Profile        `json:"profiles"`
	Settings          Settings         `json:"settings"`
	StrategyMetrics   []StrategyMetric `json:"strategyMetrics"`
	LogCount          int64            `json:"logCount"`
	DataDir           string           `json:"dataDir"`
}

type storedProfile struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Server         string   `json:"server"`
	SecretEnc      string   `json:"secretEnc,omitempty"`
	CoverHost      string   `json:"coverHost"`
	SNI            []string `json:"sni"`
	Strategy       string   `json:"strategy"`
	Fallback       bool     `json:"fallback"`
	QUIC           bool     `json:"quic"`
	PreferIPv6     bool     `json:"preferIpv6"`
	FallbackV4     bool     `json:"fallbackV4"`
	RTT            bool     `json:"rtt"`
	TLSFingerprint string   `json:"tlsFingerprint"`
	CreatedAt      int64    `json:"createdAt"`
	UpdatedAt      int64    `json:"updatedAt"`
}

func defaultSettings() Settings {
	return Settings{
		LocalPort:       DefaultPort,
		AllowLan:        false,
		AutoSystemProxy: false,
		TunMode:         false,
		AutoConnect:     false,
		LaunchAtLogin:   false,
		CloseToTray:     true,
		Theme:           "dark",
		DebugLogs:       false,
		TunIPv6:         DefaultTunIPv6,
		TunMTU:          DefaultTunMTU,
		AutoMTU:         true,
		ReprobeMinutes:  5,
	}
}

func normalizeSettings(s Settings) Settings {
	d := defaultSettings()
	if s.LocalPort == 0 {
		s.LocalPort = d.LocalPort
	}
	if s.Theme == "" {
		s.Theme = d.Theme
	}
	if s.TunIPv6 == "" {
		s.TunIPv6 = d.TunIPv6
	}
	if s.TunMTU == 0 {
		s.TunMTU = d.TunMTU
	}
	if s.ReprobeMinutes == 0 {
		s.ReprobeMinutes = d.ReprobeMinutes
	}
	return s
}

func validateSettings(s Settings) error {
	if s.LocalPort < 1024 || s.LocalPort > 65535 {
		return errors.New("本地端口必须在 1024–65535 之间")
	}
	if s.TunMTU < 1280 || s.TunMTU > 9000 {
		return errors.New("TUN MTU 必须在 1280–9000 之间")
	}
	switch s.TunIPv6 {
	case "off", "dual", "block":
	default:
		return errors.New("IPv6 策略只能是 off、dual 或 block")
	}
	if s.ReprobeMinutes < 1 || s.ReprobeMinutes > 1440 {
		return errors.New("重新探测间隔必须在 1–1440 分钟之间")
	}
	switch s.Theme {
	case "dark", "light", "system":
	default:
		return errors.New("主题只能是 dark、light 或 system")
	}
	return nil
}

func defaultProfileInput() ProfileInput {
	return ProfileInput{
		Name:       "",
		CoverHost:  DefaultCover,
		Strategy:   "auto",
		Fallback:   true,
		QUIC:       false,
		PreferIPv6: true,
		FallbackV4: true,
		RTT:        false,
	}
}

// normalizeProfileInput trims and validates user-entered connection fields.
func normalizeProfileInput(in ProfileInput, requireSecret bool) (ProfileInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Server = strings.TrimSpace(in.Server)
	in.Secret = strings.TrimSpace(in.Secret)
	in.CoverHost = strings.TrimSpace(in.CoverHost)
	in.Strategy = strings.TrimSpace(in.Strategy)
	in.TLSFingerprint = strings.TrimSpace(in.TLSFingerprint)
	if in.Strategy == "" {
		in.Strategy = "auto"
	}
	if in.CoverHost == "" {
		in.CoverHost = DefaultCover
	}
	if in.Server == "" {
		return in, errors.New("请填写服务器地址，例如 vpn.example.com:443")
	}
	hostPort, err := normalizeServer(in.Server)
	if err != nil {
		return in, err
	}
	in.Server = hostPort
	if in.Name == "" {
		host, _, _ := net.SplitHostPort(hostPort)
		in.Name = host
	}
	if requireSecret && in.Secret == "" {
		return in, errors.New("请填写共享密钥（secret）")
	}
	cleanSNI := make([]string, 0, len(in.SNI))
	seen := map[string]bool{}
	for _, item := range in.SNI {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		cleanSNI = append(cleanSNI, item)
	}
	in.SNI = cleanSNI
	return in, nil
}

func normalizeServer(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("请填写服务器地址")
	}
	raw = strings.TrimPrefix(raw, "tcp://")
	raw = strings.TrimPrefix(raw, "tls://")
	raw = strings.TrimSuffix(raw, "/")
	if host, port, err := net.SplitHostPort(raw); err == nil {
		if host == "" {
			return "", errors.New("服务器主机名不能为空")
		}
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return "", errors.New("服务器端口无效（应为 1–65535）")
		}
		return net.JoinHostPort(host, strconv.Itoa(p)), nil
	}
	// Accept an IPv6 literal without brackets, a hostname, or a host:port typo
	// that colon-splitting could not handle. A bare host defaults to 443.
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		inner := strings.TrimSuffix(strings.TrimPrefix(raw, "["), "]")
		if ip := net.ParseIP(inner); ip != nil {
			return net.JoinHostPort(ip.String(), "443"), nil
		}
		return "", errors.New("方括号中的 IPv6 地址无效")
	}
	if ip := net.ParseIP(raw); ip != nil {
		return net.JoinHostPort(ip.String(), "443"), nil
	}
	if strings.Contains(raw, ":") {
		return "", errors.New("服务器地址格式应为 host:port（IPv6 请使用 [地址]:端口）")
	}
	if strings.ContainsAny(raw, " /\\?#") {
		return "", errors.New("服务器地址包含无效字符")
	}
	return net.JoinHostPort(raw, "443"), nil
}

// parseConnectionURL accepts the tired:// links produced by TiredVPN
// (buildConnectionString) and the tired:// links printed by admin qr.
func parseConnectionURL(raw string) (ProfileInput, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ProfileInput{}, errors.New("连接链接为空")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ProfileInput{}, fmt.Errorf("无法解析连接链接: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "tired" && scheme != "tiredvpn" {
		return ProfileInput{}, errors.New("仅支持 tired:// 或 tiredvpn:// 开头的 TiredVPN 连接链接")
	}
	hostPort := u.Host
	if u.Port() == "" {
		hostPort = net.JoinHostPort(u.Hostname(), "443")
	}
	hostPort, err = normalizeServer(hostPort)
	if err != nil {
		return ProfileInput{}, fmt.Errorf("连接链接中的服务器地址无效: %w", err)
	}
	q := u.Query()
	secret := strings.TrimSpace(q.Get("secret"))
	if secret == "" {
		return ProfileInput{}, errors.New("连接链接缺少 secret 参数")
	}
	in := defaultProfileInput()
	in.Server = hostPort
	in.Secret = secret
	host, _, _ := net.SplitHostPort(hostPort)
	in.Name = host
	if q.Get("name") != "" {
		in.Name = strings.TrimSpace(q.Get("name"))
	}
	if q.Get("strategy") != "" {
		in.Strategy = strings.TrimSpace(q.Get("strategy"))
	}
	if q.Get("cover") != "" {
		in.CoverHost = strings.TrimSpace(q.Get("cover"))
	}
	if q.Get("sni") != "" {
		for _, part := range strings.Split(q.Get("sni"), ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				in.SNI = append(in.SNI, part)
			}
		}
	}
	in.Fallback = parseBoolDefault(q.Get("fallback"), true)
	in.QUIC = parseBoolDefault(q.Get("quic"), false)
	in.RTT = parseBoolDefault(q.Get("rtt"), false)
	in.PreferIPv6 = parseBoolDefault(q.Get("preferIpv6"), true)
	in.FallbackV4 = parseBoolDefault(q.Get("fallbackV4"), true)
	if q.Get("tlsFingerprint") != "" {
		in.TLSFingerprint = strings.TrimSpace(q.Get("tlsFingerprint"))
	}
	normalized, err := normalizeProfileInput(in, true)
	if err != nil {
		return ProfileInput{}, err
	}
	return normalized, nil
}

func parseBoolDefault(raw string, def bool) bool {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return def
	}
	switch raw {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	}
	return def
}

func profileFromInput(id string, in ProfileInput, existing *Profile) Profile {
	now := time.Now().Unix()
	created := now
	if existing != nil && existing.CreatedAt != 0 {
		created = existing.CreatedAt
	}
	secret := in.Secret
	if secret == "" && existing != nil {
		secret = existing.Secret
	}
	return Profile{
		ID:             id,
		Name:           in.Name,
		Server:         in.Server,
		Secret:         secret,
		SecretSet:      secret != "",
		CoverHost:      in.CoverHost,
		SNI:            append([]string(nil), in.SNI...),
		Strategy:       in.Strategy,
		Fallback:       in.Fallback,
		QUIC:           in.QUIC,
		PreferIPv6:     in.PreferIPv6,
		FallbackV4:     in.FallbackV4,
		RTT:            in.RTT,
		TLSFingerprint: in.TLSFingerprint,
		CreatedAt:      created,
		UpdatedAt:      now,
	}
}
