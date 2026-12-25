/*
 * Preview-only bridge. Loaded by the production page, but it installs itself
 * only when the page is opened with ?demo=1 and no real Wails bridge exists.
 * Every profile, IP and number here is RFC 5737 documentation data.
 */
(function () {
  'use strict';

  const params = new URLSearchParams(window.location.search);
  if (!params.has('demo')) return;
  if (window.go && window.go.main && window.go.main.App) return;

  window.__TIREDVPN_DEMO__ = true;
  window.TiredVPNDemo = { installed: true };

  const iso = (offsetSeconds) => new Date(Date.now() - offsetSeconds * 1000).toISOString();
  const clone = (value) => JSON.parse(JSON.stringify(value));
  const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

  const settings = {
    localPort: 10808,
    allowLan: false,
    autoSystemProxy: true,
    tunMode: false,
    autoConnect: false,
    launchAtLogin: false,
    closeToTray: true,
    theme: 'dark',
    debugLogs: false,
    tunIpv6: 'dual',
    tunMtu: 1280,
    autoMtu: true,
    reprobeMinutes: 5,
  };

  const profiles = [
    {
      id: 'demo-tokyo',
      name: 'Tokyo Edge',
      server: '203.0.113.42:443',
      secretSet: true,
      coverHost: 'www.cloudflare.com',
      sni: ['www.cloudflare.com'],
      strategy: 'reality',
      fallback: false,
      quic: false,
      preferIpv6: true,
      fallbackV4: true,
      rtt: false,
      tlsFingerprint: '',
      createdAt: Math.floor(Date.now() / 1000) - 86400 * 6,
      updatedAt: Math.floor(Date.now() / 1000) - 3600 * 5,
    },
    {
      id: 'demo-frankfurt',
      name: 'Frankfurt Relay',
      server: '198.51.100.24:443',
      secretSet: true,
      coverHost: 'api.googleapis.com',
      sni: [],
      strategy: 'auto',
      fallback: true,
      quic: true,
      preferIpv6: true,
      fallbackV4: true,
      rtt: false,
      tlsFingerprint: '',
      createdAt: Math.floor(Date.now() / 1000) - 86400 * 14,
      updatedAt: Math.floor(Date.now() / 1000) - 86400 * 2,
    },
  ];

  const secrets = {
    'demo-tokyo': 'demo-secret-not-a-real-key',
    'demo-frankfurt': 'demo-secret-not-a-real-key-2',
  };

  const metricSets = {
    reality: {
      id: 'reality',
      name: 'REALITY Protocol',
      available: true,
      confidence: 0.96,
      success: 31,
      failure: 1,
      latencyMs: 84,
      state: 'closed',
    },
    http2_stego: {
      id: 'http2_stego',
      name: 'HTTP/2 Steganography',
      available: true,
      confidence: 0.71,
      success: 4,
      failure: 2,
      latencyMs: 131,
      state: 'closed',
    },
    websocket_padded: {
      id: 'websocket_padded',
      name: 'WebSocket Salamander',
      available: true,
      confidence: 0.62,
      success: 2,
      failure: 1,
      latencyMs: 178,
      state: 'closed',
    },
    http_polling: {
      id: 'http_polling',
      name: 'HTTP Polling (meek-style)',
      available: false,
      confidence: 0.34,
      success: 0,
      failure: 1,
      latencyMs: 0,
      state: 'open',
    },
    seqovl: {
      id: 'seqovl',
      name: 'Seqovl',
      available: false,
      confidence: 0.4,
      success: 0,
      failure: 0,
      latencyMs: 0,
      state: 'closed',
    },
  };

  let seq = 0;
  const logs = [];
  function addLog(level, message, agoSeconds) {
    seq += 1;
    logs.push({
      seq,
      time: iso(agoSeconds == null ? 0 : agoSeconds),
      level,
      message,
    });
    if (logs.length > 800) logs.splice(0, logs.length - 800);
  }

  addLog('info', 'TiredVPN 桌面端 1.11.10 已启动（核心 1.11.9）', 46);
  addLog('info', '正在连接 "Tokyo Edge" — 203.0.113.42:443（proxy 模式，策略 reality）', 36);
  addLog('info', 'Connection pool initialized (max=64)', 35);
  addLog('info', 'Connecting to 203.0.113.42:443 (trying 1 strategies, pinned)', 34);
  addLog('info', 'Connected via REALITY Protocol (latency=84ms, attempts=1, rtt_masking=false)', 33);
  addLog('info', '隧道已建立（REALITY Protocol）', 32);
  addLog('info', '出口 IP：203.0.113.88', 31);
  addLog('debug', 'Got tunnel connection (strategy=REALITY Protocol)', 28);
  addLog('info', 'Pool stats: total=6, max=64', 21);
  addLog('warn', '第 2 个候选策略握手超时，已切换下一策略', 15);
  addLog('info', 'Connected via REALITY Protocol (latency=91ms, attempts=2, rtt_masking=false)', 14);
  addLog('info', '系统代理已指向 127.0.0.1:10808', 12);
  addLog('debug', 'HTTP CONNECT example.org:443 → 198.51.100.20:443', 5);
  addLog('info', 'Pool stats: total=12, max=64', 2);

  let connectedAt = Date.now() - 8040 * 1000;
  const state = {
    appVersion: '1.11.10',
    coreVersion: '1.11.9',
    runningAsAdmin: false,
    tunAvailable: true,
    running: true,
    status: 'connected',
    mode: 'proxy',
    profileId: 'demo-tokyo',
    profileName: 'Tokyo Edge',
    server: '203.0.113.42:443',
    strategyId: 'reality',
    strategyName: 'REALITY Protocol',
    uptimeSeconds: 8040,
    uploadBytes: 243 * 1024 * 1024,
    downloadBytes: 2.12 * 1024 * 1024 * 1024,
    uploadRate: 188 * 1024,
    downloadRate: 2.28 * 1024 * 1024,
    activeConnections: 12,
    totalConnections: 64,
    failedConnections: 1,
    exitIp: '203.0.113.88',
    lastError: '',
    connected: true,
    lastProbeError: '',
    localPort: settings.localPort,
    localSocksUrl: 'socks5://127.0.0.1:10808',
    localHttpUrl: 'http://127.0.0.1:10808',
    systemProxyEnabled: settings.autoSystemProxy,
    systemProxyActive: true,
    selectedProfileId: 'demo-tokyo',
    profiles: clone(profiles),
    settings: clone(settings),
    strategyMetrics: Object.values(metricSets).map(clone),
    logCount: seq,
    dataDir: 'C:\\Users\\you\\AppData\\Roaming\\TiredVPN',
  };

  let profileCounter = 0;
  let tickCount = 0;

  function addLogNow(level, message) {
    addLog(level, message, 0);
    state.logCount = seq;
  }

  function selectedProfile() {
    return profiles.find((p) => p.id === state.selectedProfileId) || profiles[0] || null;
  }

  function upState() {
    state.logCount = seq;
    state.profiles = clone(profiles);
    state.selectedProfileId = state.selectedProfileId;
    state.settings = clone(settings);
    state.systemProxyEnabled = settings.autoSystemProxy;
    state.systemProxyActive = state.running && settings.autoSystemProxy;
    state.localPort = settings.localPort;
    state.localSocksUrl = 'socks5://127.0.0.1:' + settings.localPort;
    state.localHttpUrl = 'http://127.0.0.1:' + settings.localPort;
  }

  function applyDisconnectedView() {
    const p = selectedProfile();
    state.running = false;
    state.status = 'disconnected';
    state.connected = false;
    state.exitIp = '';
    state.strategyId = '';
    state.strategyName = '';
    state.uptimeSeconds = 0;
    state.uploadRate = 0;
    state.downloadRate = 0;
    state.activeConnections = 0;
    state.totalConnections = 0;
    state.failedConnections = 0;
    state.profileId = p ? p.id : '';
    state.profileName = p ? p.name : '';
    state.server = p ? p.server : '';
    state.mode = settings.tunMode ? 'tun' : 'proxy';
    state.systemProxyActive = false;
  }

  setInterval(() => {
    tickCount += 1;
    if (state.running && state.status === 'connected') {
      state.uptimeSeconds += 1;
      const wave = 0.78 + 0.22 * Math.sin(tickCount / 3.7);
      state.uploadRate = Math.max(0, Math.round(state.uploadRate * 0.72 + 172 * 1024 * wave * 0.28));
      state.downloadRate = Math.max(0, Math.round(state.downloadRate * 0.66 + (2.15 + 0.55 * Math.sin(tickCount / 2.9)) * 1024 * 1024 * 0.34));
      state.uploadBytes += Math.round(state.uploadRate * 0.8);
      state.downloadBytes += Math.round(state.downloadRate * 0.8);
      if (tickCount % 9 === 0) {
        state.activeConnections = Math.max(3, state.activeConnections + (tickCount % 2 ? 1 : -1));
      }
      if (tickCount % 45 === 0) {
        addLogNow('info', 'Pool stats: total=' + state.activeConnections + ', max=64');
      }
    }
  }, 800);

  async function simulateConnect(id) {
    state.running = true;
    state.status = 'connecting';
    state.connected = false;
    state.exitIp = '';
    state.lastError = '';
    state.lastProbeError = '';
    state.profileId = id;
    state.profileName = profiles.find((p) => p.id === id).name;
    state.server = profiles.find((p) => p.id === id).server;
    state.mode = settings.tunMode ? 'tun' : 'proxy';
    state.strategyId = '';
    state.strategyName = '';
    state.uploadRate = 0;
    state.downloadRate = 0;
    state.activeConnections = 0;
    state.totalConnections = 0;
    state.failedConnections = 0;
    state.uptimeSeconds = 0;
    state.uploadBytes = 0;
    state.downloadBytes = 0;
    addLogNow('info', '正在连接 "' + state.profileName + '" — ' + state.server + '（' + state.mode + ' 模式，策略 ' + (profiles.find((p) => p.id === id).strategy || 'auto') + '）');
    await wait(1250);
    if (!state.running || state.selectedProfileId !== id) return;
    state.status = 'connected';
    state.connected = true;
    connectedAt = Date.now();
    state.strategyId = 'reality';
    state.strategyName = 'REALITY Protocol';
    state.exitIp = '203.0.113.88';
    state.uploadRate = 183 * 1024;
    state.downloadRate = 2.21 * 1024 * 1024;
    state.activeConnections = 6;
    state.totalConnections = 6;
    addLogNow('info', 'Connected via REALITY Protocol (latency=84ms, attempts=1, rtt_masking=false)');
    addLogNow('info', '隧道已建立（REALITY Protocol）');
    addLogNow('info', '出口 IP：203.0.113.88');
  }

  const api = {
    GetState() {
      upState();
      if (state.running && state.status === 'connected') {
        state.uptimeSeconds = Math.max(state.uptimeSeconds, Math.round((Date.now() - connectedAt) / 1000));
      }
      return clone(state);
    },
    GetLogs() {
      return clone(logs);
    },
    ClearLogs() {
      logs.length = 0;
      seq = 0;
      state.logCount = 0;
      addLogNow('info', '日志已清空');
    },
    async Start(profileId) {
      if (!profiles.length) throw new Error('还没有配置：请先在“配置”页添加服务器，或导入连接链接');
      const id = profileId || state.selectedProfileId || profiles[0].id;
      if (!profiles.some((p) => p.id === id)) throw new Error('找不到该配置');
      state.selectedProfileId = id;
      if (settings.tunMode && !state.runningAsAdmin) {
        throw new Error('TUN 模式需要管理员权限，请退出后右键“以管理员身份运行”');
      }
      await simulateConnect(id);
    },
    async Stop() {
      if (!state.running) return;
      addLogNow('info', '正在断开连接…');
      state.status = 'stopping';
      await wait(260);
      addLogNow('info', '连接已断开');
      applyDisconnectedView();
    },
    async AddProfile(input) {
      if (!input || !String(input.server || '').trim()) throw new Error('请填写服务器地址，例如 vpn.example.com:443');
      if (!String(input.secret || '').trim()) throw new Error('请填写共享密钥（secret）');
      profileCounter += 1;
      const id = 'demo-added-' + profileCounter;
      const p = {
        id,
        name: String(input.name || '').trim() || String(input.server).split(':')[0] || 'New profile',
        server: String(input.server).trim(),
        secretSet: true,
        coverHost: String(input.coverHost || '').trim() || 'api.googleapis.com',
        sni: Array.isArray(input.sni) ? input.sni : [],
        strategy: input.strategy || 'auto',
        fallback: input.fallback !== false,
        quic: Boolean(input.quic),
        preferIpv6: input.preferIpv6 !== false,
        fallbackV4: input.fallbackV4 !== false,
        rtt: Boolean(input.rtt),
        tlsFingerprint: input.tlsFingerprint || '',
        createdAt: Math.floor(Date.now() / 1000),
        updatedAt: Math.floor(Date.now() / 1000),
      };
      profiles.push(p);
      secrets[id] = String(input.secret).trim();
      if (!state.running) state.selectedProfileId = id;
      return clone(p);
    },
    async UpdateProfile(id, input) {
      const i = profiles.findIndex((p) => p.id === id);
      if (i < 0) throw new Error('找不到该配置');
      const old = profiles[i];
      const next = {
        ...old,
        name: String(input.name || '').trim() || old.name,
        server: String(input.server || '').trim() || old.server,
        coverHost: String(input.coverHost || '').trim() || 'api.googleapis.com',
        sni: Array.isArray(input.sni) ? input.sni : [],
        strategy: input.strategy || 'auto',
        fallback: input.fallback !== false,
        quic: Boolean(input.quic),
        preferIpv6: input.preferIpv6 !== false,
        fallbackV4: input.fallbackV4 !== false,
        rtt: Boolean(input.rtt),
        tlsFingerprint: input.tlsFingerprint || '',
        updatedAt: Math.floor(Date.now() / 1000),
      };
      if (input.secret && String(input.secret).trim()) secrets[id] = String(input.secret).trim();
      profiles[i] = next;
      return clone(next);
    },
    async DeleteProfile(id) {
      if (state.running && state.profileId === id) throw new Error('请先断开连接，再删除当前正在使用的配置');
      const i = profiles.findIndex((p) => p.id === id);
      if (i < 0) throw new Error('找不到该配置');
      profiles.splice(i, 1);
      delete secrets[id];
      if (state.selectedProfileId === id) state.selectedProfileId = profiles[0] ? profiles[0].id : '';
      upState();
    },
    async SelectProfile(id) {
      if (state.running && state.profileId !== id) throw new Error('请先断开连接，再切换配置');
      if (!profiles.some((p) => p.id === id)) throw new Error('找不到该配置');
      state.selectedProfileId = id;
    },
    async ImportConnectionURL(raw) {
      let u;
      try {
        u = new URL(String(raw).trim());
      } catch (e) {
        throw new Error('无法解析连接链接');
      }
      if (!['tired:', 'tiredvpn:'].includes(u.protocol)) throw new Error('仅支持 tired:// 或 tiredvpn:// 开头的 TiredVPN 连接链接');
      const q = u.searchParams;
      if (!q.get('secret')) throw new Error('连接链接缺少 secret 参数');
      return api.AddProfile({
        name: u.hostname,
        server: u.hostname + ':' + (u.port || '443'),
        secret: q.get('secret'),
        coverHost: q.get('cover') || 'api.googleapis.com',
        sni: q.get('sni') ? q.get('sni').split(',').map((s) => s.trim()).filter(Boolean) : [],
        strategy: q.get('strategy') || 'auto',
        fallback: q.get('fallback') !== 'false',
        quic: q.get('quic') === 'true',
        preferIpv6: q.get('preferIpv6') !== 'false',
        fallbackV4: q.get('fallbackV4') !== 'false',
        rtt: q.get('rtt') === 'true',
        tlsFingerprint: q.get('tlsFingerprint') || '',
      });
    },
    async ExportConnectionURL(id) {
      const p = profiles.find((x) => x.id === id);
      if (!p) throw new Error('找不到该配置');
      const q = new URLSearchParams();
      q.set('secret', secrets[id] || 'demo-secret-not-a-real-key');
      q.set('strategy', p.strategy);
      q.set('quic', String(p.quic));
      q.set('cover', p.coverHost);
      if (p.sni && p.sni.length) q.set('sni', p.sni.join(','));
      q.set('rtt', String(p.rtt));
      q.set('fallback', String(p.fallback));
      return 'tired://' + p.server + '?' + q.toString();
    },
    async SetSystemProxyEnabled(enabled) {
      settings.autoSystemProxy = Boolean(enabled);
      upState();
      addLogNow('info', enabled ? '系统代理已指向 127.0.0.1:' + settings.localPort : '已恢复原始系统代理设置');
    },
    async SetTunMode(enabled) {
      if (state.running) throw new Error('请先断开连接，再修改 TUN 相关设置');
      if (enabled && !state.runningAsAdmin) throw new Error('TUN 模式需要管理员权限，请退出后右键“以管理员身份运行”');
      if (enabled && !state.tunAvailable) throw new Error('缺少 wintun.dll，无法启用 TUN 模式');
      settings.tunMode = Boolean(enabled);
      state.mode = settings.tunMode ? 'tun' : 'proxy';
      upState();
      addLogNow('info', enabled ? '已启用 TUN 模式，将在下次连接时接管系统流量' : '已关闭 TUN 模式，将使用本地代理入口');
    },
    async UpdateSettings(next) {
      if (!next || typeof next !== 'object') throw new Error('设置无效');
      const merged = { ...settings, ...next };
      if (!Number.isFinite(Number(merged.localPort)) || merged.localPort < 1024 || merged.localPort > 65535) {
        throw new Error('本地端口必须在 1024–65535 之间');
      }
      if (state.running) {
        const fixed = ['localPort', 'allowLan', 'tunMode', 'tunIpv6', 'tunMtu', 'autoMtu', 'reprobeMinutes'];
        for (const key of fixed) {
          if (String(merged[key]) !== String(settings[key])) {
            throw new Error('请先断开连接，再修改端口、TUN 或 TUN 相关设置');
          }
        }
      }
      if (merged.tunMode && !settings.tunMode && !state.runningAsAdmin) {
        throw new Error('TUN 模式需要管理员权限，请退出后右键“以管理员身份运行”');
      }
      if (merged.tunMode && !settings.tunMode && !state.tunAvailable) {
        throw new Error('缺少 wintun.dll，无法启用 TUN 模式');
      }
      Object.assign(settings, merged);
      upState();
      return clone(settings);
    },
    async RefreshExitIP() {
      if (!state.running) throw new Error('尚未连接');
      state.exitIp = '203.0.113.88';
      addLogNow('info', '出口 IP：' + state.exitIp);
      return state.exitIp;
    },
    CopyText(text) {
      if (navigator.clipboard && navigator.clipboard.writeText) return navigator.clipboard.writeText(text);
      return undefined;
    },
    OpenExternal(url) {
      window.open(String(url), '_blank', 'noopener,noreferrer');
    },
    ExportLogs() {
      const text = logs.map((l) => l.time + ' ' + l.level.toUpperCase() + ' ' + l.message).join('\r\n');
      const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = 'tiredvpn-demo-logs.txt';
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      return Promise.resolve('tiredvpn-demo-logs.txt');
    },
    OpenDataDir() {
      return Promise.resolve();
    },
    async RelaunchAsAdmin() {
      state.runningAsAdmin = true;
      addLogNow('info', '演示模式：已模拟以管理员身份重新启动');
    },
  };

  window.go = { main: { App: api } };
})();
