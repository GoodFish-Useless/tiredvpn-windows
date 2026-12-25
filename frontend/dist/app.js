/* TiredVPN for Windows — UI controller. No framework, no external requests. */
(function () {
  'use strict';

  const api = window.go && window.go.main && window.go.main.App;
  const isDemo = Boolean(window.__TIREDVPN_DEMO__);
  const H = 48;

  const PAGES = {
    dashboard: { title: '仪表盘', eyebrow: '概览' },
    profiles: { title: '配置', eyebrow: '连接配置' },
    proxies: { title: '策略', eyebrow: '隧道引擎' },
    connections: { title: '连接', eyebrow: '实时流量' },
    logs: { title: '日志', eyebrow: '诊断与事件' },
    settings: { title: '设置', eyebrow: '偏好与系统集成' },
  };

  const BUILTIN_STRATEGIES = [
    { id: 'reality', name: 'REALITY 协议', desc: 'uTLS 浏览器指纹与服务端密钥确认，默认首选' },
    { id: 'http_polling', name: 'HTTP Polling', desc: '短轮询 HTTP 请求，规避长连接检测' },
    { id: 'http2_stego', name: 'HTTP/2 隐写', desc: '把隧道数据藏进真实的 HTTP/2 帧' },
    { id: 'seqovl', name: 'Seqovl', desc: '序列重叠，干扰有状态 DPI 的重组' },
    { id: 'websocket_padded', name: 'WebSocket Salamander', desc: '带混淆填充的 WebSocket 传输' },
    { id: 'morph_Yandex Video', name: '流量形态 · Yandex Video', desc: '把流量形态塑造成视频流' },
    { id: 'morph_VK Video', name: '流量形态 · VK Video', desc: '把流量形态塑造成 VK 视频流' },
    { id: 'morph_Baidu Video', name: '流量形态 · Baidu Video', desc: '把流量形态塑造成百度视频流' },
    { id: 'morph_Aparat Video', name: '流量形态 · Aparat Video', desc: '把流量形态塑造成 Aparat 视频流' },
    { id: 'geneva_russia', name: 'Geneva · Russia TSPU', desc: '面向俄罗斯 TSPU 的数据包规则' },
    { id: 'geneva_china', name: 'Geneva · China GFW', desc: '面向中国 GFW 的数据包规则' },
    { id: 'geneva_iran', name: 'Geneva · Iran DPI', desc: '面向伊朗 DPI 的数据包规则' },
    { id: 'antiprobe', name: 'Anti-Probe', desc: '伪装成普通站点，只对已认证客户端显形' },
    { id: 'confusion_0', name: '协议混淆 · DNS', desc: '把流量伪装成 DNS over TLS' },
    { id: 'confusion_1', name: '协议混淆 · HTTP', desc: '把流量伪装成普通 HTTP TLS 会话' },
    { id: 'confusion_2', name: '协议混淆 · SSH', desc: '把流量伪装成 SSH 连接' },
    { id: 'confusion_3', name: '协议混淆 · SMTP', desc: '把流量伪装成邮件传输' },
    { id: 'confusion_4', name: '协议混淆 · Multi-Layer', desc: '多层混淆叠加的变体' },
    { id: 'ssh_camouflage', name: 'SSH Camouflage', desc: '把隧道藏在 SSH 协议之下' },
    { id: 'imap_camouflage', name: 'IMAP Camouflage', desc: '把隧道藏在 IMAP 邮件协议之下' },
    { id: 'state_exhaustion', name: 'State Table Exhaustion', desc: '用诱饵连接填满 DPI 状态表' },
  ];

  const EXTRA_STRATEGIES = [
    { id: 'quic_salamander', name: 'QUIC Salamander' },
    { id: 'quic', name: 'QUIC Tunnel' },
    { id: 'icmp_tunnel', name: 'ICMP Tunnel' },
    { id: 'mesh_relay', name: 'Mesh Relay' },
  ];

  const STRATEGY_BADGES = {
    reality: ['RE', 'accent'],
    http_polling: ['HP', 'indigo'],
    http2_stego: ['H2', 'indigo'],
    seqovl: ['SQ', 'green'],
    websocket_padded: ['WS', 'green'],
    geneva_russia: ['GR', 'accent'],
    geneva_china: ['GC', 'accent'],
    geneva_iran: ['GI', 'accent'],
    antiprobe: ['AP', 'indigo'],
    ssh_camouflage: ['SS', 'green'],
    imap_camouflage: ['IM', 'green'],
    state_exhaustion: ['EX', 'accent'],
    quic_salamander: ['QS', 'indigo'],
    quic: ['QC', 'indigo'],
  };

  const BRAND_MARK = `<svg viewBox="0 0 48 48" aria-hidden="true"><rect x="2" y="2" width="44" height="44" rx="14" fill="url(#brand-gradient)"/><path d="M13 15.5c0-1.4 1.1-2.5 2.5-2.5h17c1.4 0 2.5 1.1 2.5 2.5v2c0 1.4-1.1 2.5-2.5 2.5H28v13.5c0 1.4-1.1 2.5-2.5 2.5h-3c-1.4 0-2.5-1.1-2.5-2.5V20h-4.5C14.1 20 13 18.9 13 17.5z" fill="#1c1720"/><circle cx="35.5" cy="33.5" r="4.5" fill="#1c1720"/><path d="M35.5 31v5M33 33.5h5" stroke="#ffb27c" stroke-width="1.8" stroke-linecap="round"/></svg>`;

  const state = {
    current: null,
    logs: [],
    logsSeq: -1,
    route: 'dashboard',
    modal: false,
    sig: {},
    seenLogCount: 0,
    logQuery: '',
    logLevel: 'all',
    logsAuto: true,
    logsKey: '',
    settingsDirty: false,
    settingsSig: '',
    savedTheme: '',
    hero: null,
    pollError: '',
    lastHistoryAt: 0,
    history: { up: new Array(32).fill(0), down: new Array(32).fill(0) },
    refreshing: false,
  };

  // -----------------------------------------------------------------------
  // Formatting helpers
  // -----------------------------------------------------------------------

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, (ch) => ({
      '&': '&amp;',
      '<': '&lt;',
      '>': '&gt;',
      '"': '&quot;',
      "'": '&#39;',
    })[ch]);
  }

  function icon(name, cls) {
    return `<svg class="icon${cls ? ' ' + cls : ''}" aria-hidden="true"><use href="#i-${name}"></use></svg>`;
  }

  function $(selector, root) {
    return (root || document).querySelector(selector);
  }

  function $$(selector, root) {
    return Array.from((root || document).querySelectorAll(selector));
  }

  function setText(id, text) {
    const el = document.getElementById(id);
    if (el && el.textContent !== String(text)) el.textContent = String(text);
  }

  function setHtml(id, html) {
    const el = document.getElementById(id);
    if (el) el.innerHTML = html;
  }

  function pad2(value) {
    return String(value).padStart(2, '0');
  }

  function fmtBytes(value) {
    const parts = fmtBytesParts(value);
    return parts.value + ' ' + parts.unit;
  }

  function fmtBytesParts(raw) {
    let n = Math.max(0, Number(raw) || 0);
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    while (n >= 1024 && i < units.length - 1) {
      n /= 1024;
      i += 1;
    }
    const value = i === 0 ? String(Math.round(n)) : n.toFixed(n >= 100 ? 0 : n >= 10 ? 1 : 2).replace(/\.0+$|(\.\d*[1-9])0+$/, '$1');
    return { value, unit: units[i] };
  }

  function fmtRateParts(raw) {
    const parts = fmtBytesParts(raw);
    parts.unit += '/s';
    return parts;
  }

  function fmtRate(raw) {
    const parts = fmtRateParts(raw);
    return parts.value + ' ' + parts.unit;
  }

  function fmtRateShort(raw) {
    const parts = fmtRateParts(raw);
    return parts.value + parts.unit.replace('/s', '') + '/s';
  }

  function fmtUptime(rawSeconds) {
    const total = Math.max(0, Math.floor(Number(rawSeconds) || 0));
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    return pad2(h) + ':' + pad2(m) + ':' + pad2(s);
  }

  function fmtDate(seconds) {
    if (!seconds) return '—';
    const d = new Date(seconds * 1000);
    if (Number.isNaN(d.getTime())) return '—';
    return (d.getMonth() + 1) + ' 月 ' + d.getDate() + ' 日';
  }

  function fmtClock(iso) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '--:--:--';
    return pad2(d.getHours()) + ':' + pad2(d.getMinutes()) + ':' + pad2(d.getSeconds());
  }

  function fmtMinutes(minutes) {
    const m = Number(minutes) || 0;
    return m >= 60 && m % 60 === 0 ? (m / 60) + ' 小时' : m + ' 分钟';
  }

  function friendlyStrategy(id) {
    if (!id || id === 'auto') return '自动选择';
    const known = BUILTIN_STRATEGIES.find((s) => s.id === id) || EXTRA_STRATEGIES.find((s) => s.id === id);
    return known ? known.name : id;
  }

  function strategyBadge(id, index) {
    if (STRATEGY_BADGES[id]) return STRATEGY_BADGES[id];
    const raw = String(id || 'tv').replace(/[^a-zA-Z0-9]/g, '');
    const letters = (raw.slice(0, 2) || 'TV').toUpperCase();
    return [letters, ['accent', 'indigo', 'green'][(index || 0) % 3]];
  }

  function strategyById(id) {
    return BUILTIN_STRATEGIES.find((s) => s.id === id) || EXTRA_STRATEGIES.find((s) => s.id === id) || null;
  }

  function errorText(err) {
    if (!err) return '发生了未知错误';
    if (typeof err === 'string') return err;
    if (err.message) return err.message;
    try {
      return JSON.stringify(err);
    } catch (_) {
      return String(err);
    }
  }

  function selectedProfile(s) {
    const list = (s && s.profiles) || [];
    return list.find((p) => p.id === s.selectedProfileId) || list[0] || null;
  }

  function activeProfile(s) {
    if (s.running && s.profileId) {
      return ((s.profiles || []).find((p) => p.id === s.profileId)) || selectedProfile(s);
    }
    return selectedProfile(s);
  }

  function sigChanged(key, signature) {
    if (state.sig[key] === signature) return false;
    state.sig[key] = signature;
    return true;
  }

  // -----------------------------------------------------------------------
  // Theme, sidebar, chrome
  // -----------------------------------------------------------------------

  function resolvedTheme(theme) {
    if (theme === 'system') {
      return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    }
    return theme === 'light' ? 'light' : 'dark';
  }

  function applyTheme(theme) {
    const resolved = resolvedTheme(theme);
    document.body.classList.remove('theme-dark', 'theme-light');
    document.body.classList.add('theme-' + resolved);
    document.body.dataset.theme = resolved;
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', resolved === 'dark' ? '#0b0c12' : '#f5f3f9');
    const use = document.querySelector('#theme-toggle use');
    if (use) use.setAttribute('href', resolved === 'dark' ? '#i-sun' : '#i-moon');
  }

  function toggleSidebar(force) {
    const sidebar = document.getElementById('sidebar');
    const collapsed = typeof force === 'boolean' ? force : !sidebar.classList.contains('is-collapsed');
    sidebar.classList.toggle('is-collapsed', collapsed);
    const btn = document.getElementById('sidebar-collapse');
    btn.title = collapsed ? '展开侧栏' : '折叠侧栏';
    btn.setAttribute('aria-label', btn.title);
    try {
      localStorage.setItem('tiredvpn.sidebar', collapsed ? '1' : '0');
    } catch (_) {
      /* storage can be disabled; collapse still works for this run */
    }
  }

  function statusTone(status) {
    if (status === 'connected') return 'is-connected';
    if (status === 'connecting' || status === 'stopping') return 'is-connecting';
    if (status === 'error') return 'is-error';
    return '';
  }

  function statusLabel(status) {
    return { connected: '已连接', connecting: '正在连接', stopping: '正在断开', error: '连接出错', disconnected: '未连接' }[status] || '未连接';
  }

  function updateChrome(s) {
    if (!s) return;
    const meta = PAGES[state.route] || PAGES.dashboard;
    setText('page-title', meta.title);
    setText('page-eyebrow', meta.eyebrow);
    $$('.nav-item[data-route]').forEach((item) => item.classList.toggle('is-active', item.dataset.route === state.route));

    const tone = statusTone(s.status);
    for (const id of ['topbar-status', 'side-status']) {
      const el = document.getElementById(id);
      if (!el) continue;
      el.classList.remove('is-connected', 'is-connecting', 'is-error');
      if (tone) el.classList.add(tone);
    }
    setText('topbar-status-text', statusLabel(s.status));
    const heroChip = document.querySelector('#hero-chips .hero-chip.is-connected, #hero-chips .hero-chip.is-connecting, #hero-chips .hero-chip.is-error');
    if (heroChip) {
      heroChip.classList.remove('is-connected', 'is-connecting', 'is-error');
      if (tone) heroChip.classList.add(tone);
    }

    const prof = activeProfile(s);
    let sideTitle = '未连接';
    let sideSub = '选择配置后开始';
    if (s.status === 'connected') {
      sideTitle = s.profileName || '已连接';
      sideSub = (s.exitIp ? '出口 ' + s.exitIp : '隧道已建立') + (s.mode === 'tun' ? ' · TUN' : ' · 代理');
    } else if (s.status === 'connecting') {
      sideTitle = '正在连接…';
      sideSub = s.server || (prof && prof.server) || '正在选择策略';
    } else if (s.status === 'stopping') {
      sideTitle = '正在断开…';
      sideSub = '正在恢复系统代理';
    } else if (s.status === 'error') {
      sideTitle = '连接出错';
      sideSub = '打开仪表盘查看原因';
    } else if (!s.profiles || !s.profiles.length) {
      sideTitle = '尚未配置';
      sideSub = '点击添加第一个配置';
    } else if (prof) {
      sideTitle = prof.name;
      sideSub = '未连接 · ' + prof.server;
    }
    setText('side-status-title', sideTitle);
    setText('side-status-sub', sideSub);
    setText('side-core-version', s.coreVersion || s.appVersion || '—');
    setText('side-admin-state', s.runningAsAdmin ? '管理员' : '当前用户');
    setText('nav-profile-count', String((s.profiles || []).length));
    setText('selected-profile-name', prof ? prof.name : '未选择配置');
    setText('selected-profile-host', prof ? prof.server : '在“配置”页添加服务器');

    const quick = document.getElementById('quick-connect');
    if (quick) {
      const running = Boolean(s.running);
      quick.classList.toggle('is-running', running);
      quick.title = running ? '断开连接' : '连接';
      quick.setAttribute('aria-label', quick.title);
      const wantIcon = running ? 'stop' : 'power';
      if (quick.dataset.icon !== wantIcon) {
        quick.dataset.icon = wantIcon;
        quick.innerHTML = icon(wantIcon);
      }
    }

    const demoBadge = document.getElementById('demo-badge');
    if (demoBadge) {
      demoBadge.hidden = !isDemo;
      demoBadge.style.display = isDemo ? '' : 'none';
    }

    if (state.route === 'logs' && s.logCount !== state.seenLogCount) state.seenLogCount = s.logCount;
    const logDot = document.getElementById('nav-log-dot');
    if (logDot) logDot.hidden = !(s.logCount !== state.seenLogCount && state.route !== 'logs');

    if (s.settings.theme !== state.savedTheme) {
      state.savedTheme = s.settings.theme;
      if (state.route !== 'settings' || !state.settingsDirty) applyTheme(s.settings.theme);
    }
  }

  // -----------------------------------------------------------------------
  // Toasts
  // -----------------------------------------------------------------------

  function toast(message, type) {
    const stack = document.getElementById('toast-stack');
    if (!stack) return;
    const kind = type || 'info';
    const el = document.createElement('div');
    el.className = 'toast ' + kind;
    el.setAttribute('role', kind === 'error' ? 'alert' : 'status');
    el.innerHTML = icon(kind === 'success' ? 'check' : kind === 'error' ? 'alert' : 'info') + '<span>' + esc(message) + '</span>';
    stack.appendChild(el);
    while (stack.children.length > 4) stack.removeChild(stack.firstElementChild);
    const remove = () => {
      if (!el.isConnected) return;
      el.classList.add('leaving');
      setTimeout(() => el.remove(), 240);
    };
    setTimeout(remove, kind === 'error' ? 5200 : 3400);
    el.addEventListener('click', remove);
  }

  // -----------------------------------------------------------------------
  // Sparkline and traffic chart
  // -----------------------------------------------------------------------

  function smoothPath(points) {
    if (!points.length) return '';
    if (points.length === 1) return 'M ' + points[0].x + ' ' + points[0].y;
    let d = 'M ' + points[0].x + ' ' + points[0].y;
    for (let i = 0; i < points.length - 1; i += 1) {
      const p0 = points[i - 1] || points[i];
      const p1 = points[i];
      const p2 = points[i + 1];
      const p3 = points[i + 2] || p2;
      const c1x = p1.x + (p2.x - p0.x) / 6;
      const c1y = p1.y + (p2.y - p0.y) / 6;
      const c2x = p2.x - (p3.x - p1.x) / 6;
      const c2y = p2.y - (p3.y - p1.y) / 6;
      d += ' C ' + c1x.toFixed(1) + ' ' + c1y.toFixed(1) + ', ' + c2x.toFixed(1) + ' ' + c2y.toFixed(1) + ', ' + p2.x.toFixed(1) + ' ' + p2.y.toFixed(1);
    }
    return d;
  }

  function drawSparkline(el, values, dir) {
    if (!el) return;
    const W = 220;
    const Hh = 64;
    const n = values.length;
    const max = Math.max(...values, 1024);
    const points = values.map((v, i) => ({
      x: n > 1 ? (i / (n - 1)) * W : W,
      y: Hh - 5 - Math.max(0, Math.min(1, v / max)) * (Hh - 12),
    }));
    const line = smoothPath(points);
    const area = line ? line + ' L ' + W + ' ' + Hh + ' L 0 ' + Hh + ' Z' : '';
    const last = points[points.length - 1];
    const gid = 'spark-' + dir + '-grad';
    el.innerHTML =
      '<defs><linearGradient id="' + gid + '" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--spark);stop-opacity:.32"/><stop offset="1" style="stop-color:var(--spark);stop-opacity:0"/></linearGradient></defs>' +
      '<line class="spark-grid" x1="0" y1="' + Hh / 2 + '" x2="' + W + '" y2="' + Hh / 2 + '"/>' +
      (area ? '<path class="spark-area" fill="url(#' + gid + ')" d="' + area + '"/>' : '') +
      (line ? '<path class="spark-line" d="' + line + '"/>' : '') +
      (last ? '<circle class="spark-last" cx="' + last.x + '" cy="' + last.y + '" r="2.8"/>' : '');
  }

  function niceMax(value) {
    if (!value || value <= 0) return 1;
    const exp = Math.floor(Math.log10(value));
    const f = value / Math.pow(10, exp);
    const nf = f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10;
    return nf * Math.pow(10, exp);
  }

  function drawTrafficChart() {
    const host = document.getElementById('traffic-chart');
    if (!host) return;
    const W = Math.max(360, Math.floor(host.clientWidth || 620));
    const Hh = Math.max(200, Math.floor(host.clientHeight || 246));
    const padL = 49;
    const padR = 12;
    const padT = 12;
    const padB = 25;
    const up = state.history.up;
    const down = state.history.down;
    const n = Math.max(up.length, down.length, 2);
    const all = up.concat(down);
    const peak = Math.max(...all, 0);
    const top = Math.max(1024, niceMax(peak * 1.12));
    const x = (i) => padL + (i / (n - 1)) * (W - padL - padR);
    const y = (v) => Hh - padB - (Math.max(0, Math.min(1, v / top))) * (Hh - padT - padB);
    const toPoints = (arr) => arr.map((v, i) => ({ x: x(i), y: y(v) }));
    const upPts = toPoints(up);
    const downPts = toPoints(down);
    const line = (pts) => smoothPath(pts);
    const area = (pts) => {
      if (!pts.length) return '';
      return line(pts) + ' L ' + x(n - 1) + ' ' + (Hh - padB) + ' L ' + padL + ' ' + (Hh - padB) + ' Z';
    };
    let grid = '';
    for (let i = 0; i <= 4; i += 1) {
      const value = (top * i) / 4;
      const yy = y(value);
      grid += '<line class="chart-grid" x1="' + padL + '" y1="' + yy + '" x2="' + (W - padR) + '" y2="' + yy + '"/>';
      grid += '<text class="axis-label" x="' + (padL - 7) + '" y="' + (yy + 3) + '" text-anchor="end">' + esc(fmtRateShort(value)) + '</text>';
    }
    const xLabels = [[0, '−40 秒'], [0.25, '−30 秒'], [0.5, '−20 秒'], [0.75, '−10 秒'], [1, '现在']];
    let xl = '';
    for (const [f, label] of xLabels) {
      const xx = padL + f * (W - padL - padR);
      xl += '<text class="axis-label" x="' + xx + '" y="' + (Hh - 6) + '" text-anchor="' + (f === 0 ? 'start' : f === 1 ? 'end' : 'middle') + '">' + label + '</text>';
    }
    const hasData = peak > 1 || (state.current && state.current.connected);
    const svg =
      '<svg viewBox="0 0 ' + W + ' ' + Hh + '" role="img" aria-label="上传与下载速率曲线">' +
      '<defs>' +
      '<linearGradient id="trafficGradUp" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--accent);stop-opacity:.24"/><stop offset="1" style="stop-color:var(--accent);stop-opacity:0"/></linearGradient>' +
      '<linearGradient id="trafficGradDown" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--blue);stop-opacity:.24"/><stop offset="1" style="stop-color:var(--blue);stop-opacity:0"/></linearGradient>' +
      '</defs>' +
      grid +
      '<path class="chart-legend-area" fill="url(#trafficGradUp)" d="' + area(upPts) + '"/>' +
      '<path class="chart-legend-area" fill="url(#trafficGradDown)" d="' + area(downPts) + '"/>' +
      '<path class="chart-legend-line" style="stroke:var(--accent)" d="' + line(upPts) + '"/>' +
      '<path class="chart-legend-line" style="stroke:var(--blue)" d="' + line(downPts) + '"/>' +
      xl +
      '</svg>' +
      (hasData ? '' : '<div class="chart-empty">连接建立后，这里会绘制实时上传与下载速率</div>');
    host.innerHTML = svg;
  }

  // -----------------------------------------------------------------------
  // Dashboard
  // -----------------------------------------------------------------------

  function renderDashboardShell() {
    return `
      <div class="page-inner enter" id="dashboard-inner">
        <div class="top-grid">
          <article class="hero" id="hero-card" aria-labelledby="hero-title">
            <span class="hero-orbit orbit-a" aria-hidden="true"></span>
            <span class="hero-orbit orbit-b" aria-hidden="true"></span>
            <span class="hero-orbit orbit-c" aria-hidden="true"></span>
            <div class="hero-content">
              <div class="hero-chips" id="hero-chips"></div>
              <h2 id="hero-title"></h2>
              <p class="hero-subtitle" id="hero-sub"></p>
              <div class="hero-meta" id="hero-meta"></div>
            </div>
            <div class="hero-action">
              <button class="power-button" id="hero-power" type="button" data-action="toggle-connection" aria-label="连接或断开"></button>
              <span class="hero-action-label" id="hero-action-label"></span>
              <span class="hero-action-note" id="hero-action-note"></span>
            </div>
          </article>
          ${speedCardShell('up', '上传')}
          ${speedCardShell('down', '下载')}
        </div>
        <div class="quick-grid">
          <article class="toggle-card">
            <span class="toggle-icon">${icon('globe')}</span>
            <div class="toggle-copy">
              <div class="toggle-title-line"><h3>系统代理</h3><span class="chip" id="sysproxy-chip">自动</span></div>
              <p>连接后把 Windows 系统代理指向本机入口，断开时恢复原设置。</p>
              <span class="toggle-state" id="sysproxy-state"></span>
            </div>
            <button class="switch" id="switch-system-proxy" type="button" role="switch" aria-checked="false" aria-label="系统代理" data-action="toggle-system-proxy"></button>
          </article>
          <article class="toggle-card">
            <span class="toggle-icon indigo">${icon('shield')}</span>
            <div class="toggle-copy">
              <div class="toggle-title-line"><h3>TUN 模式</h3><span class="chip" id="tun-chip">全局路由</span></div>
              <p>通过 Wintun 虚拟网卡接管整机流量，需要管理员权限。</p>
              <span class="toggle-state" id="tun-state"></span>
            </div>
            <button class="switch" id="switch-tun" type="button" role="switch" aria-checked="false" aria-label="TUN 模式" data-action="toggle-tun"></button>
          </article>
          <article class="port-card">
            <div class="port-head">${icon('server')}<h3>本地代理入口</h3><span class="chip" id="port-scope-chip">仅本机</span></div>
            <div class="endpoint-row">
              <span class="endpoint-kind">SOCKS5</span>
              <code id="endpoint-socks">socks5://127.0.0.1:10808</code>
              <button class="icon-button-sm" type="button" data-copy-target="endpoint-socks" title="复制 SOCKS5 地址" aria-label="复制 SOCKS5 地址">${icon('copy')}</button>
            </div>
            <div class="endpoint-row">
              <span class="endpoint-kind">HTTP</span>
              <code id="endpoint-http">http://127.0.0.1:10808</code>
              <button class="icon-button-sm" type="button" data-copy-target="endpoint-http" title="复制 HTTP 地址" aria-label="复制 HTTP 地址">${icon('copy')}</button>
            </div>
          </article>
        </div>
        <div class="dashboard-bottom">
          <article class="card card-pad">
            <div class="card-head">
              <div><h3 class="card-title">策略引擎</h3><p class="card-sub">TiredVPN 会探测当前网络下可用的传输，并按延迟与可靠性排序</p></div>
              <button class="text-link" type="button" data-route="proxies">查看全部 ${icon('chevron-right')}</button>
            </div>
            <div class="strategy-mini-list" id="dash-strategy-list"></div>
          </article>
          <article class="card card-pad">
            <div class="card-head">
              <div><h3 class="card-title">最新动态</h3><p class="card-sub">来自 TiredVPN 核心的本机日志</p></div>
              <button class="text-link" type="button" data-route="logs">全部日志 ${icon('chevron-right')}</button>
            </div>
            <div class="mini-logs" id="dash-logs"></div>
          </article>
        </div>
        <p class="dashboard-footnote">核心 1.11.9 · 所有流量只在本机 <span class="mono">127.0.0.1</span> 与你的 TiredVPN 服务器之间中转</p>
      </div>`;
  }

  function speedCardShell(dir, label) {
    return `
      <article class="card speed-card speed-${dir}">
        <div class="speed-head"><span class="speed-icon">${icon(dir === 'up' ? 'upload' : 'download')}</span>${label}</div>
        <div class="speed-value"><span id="speed-${dir}-value">0</span><span class="speed-unit" id="speed-${dir}-unit">B/s</span></div>
        <div class="speed-total">本次会话累计 <strong id="total-${dir}">0 B</strong></div>
        <div class="spark-wrap"><svg class="sparkline" id="spark-${dir}" viewBox="0 0 220 64" preserveAspectRatio="none" role="img" aria-label="${label}速率曲线"></svg></div>
      </article>`;
  }

  function heroMeta(label, value, mono) {
    return `<div class="hero-meta-item"><span class="hero-meta-label">${esc(label)}</span><span class="hero-meta-value${mono ? ' mono' : ''}">${esc(value)}</span></div>`;
  }

  function statusHeroChip(label, tone) {
    return `<span class="hero-chip ${tone || ''}"><span class="status-pulse"><span class="status-dot"></span></span>${esc(label)}</span>`;
  }

  function plainHeroChip(label) {
    return `<span class="hero-chip">${esc(label)}</span>`;
  }

  function heroModel(s, prof) {
    const modeLabel = s.mode === 'tun' ? 'TUN 模式' : '本地代理';
    const configured = (prof && prof.strategy) || 'auto';
    const configuredLabel = friendlyStrategy(configured);
    if (s.running) {
      if (s.status === 'connected') {
        return {
          chips: [statusHeroChip('已连接', 'is-connected'), plainHeroChip(modeLabel), prof ? plainHeroChip(prof.name) : ''],
          title: s.exitIp || '隧道已连接',
          sub: (s.profileName || 'TiredVPN') + ' · ' + s.server + ' · ' + (s.strategyName || s.strategyId || configuredLabel),
          meta: [
            ['生效策略', s.strategyName || s.strategyId || '—', false],
            ['运行时间', fmtUptime(s.uptimeSeconds), true],
            ['当前配置', s.profileName || '—', false],
          ],
          actionLabel: '断开连接',
          note: s.mode === 'tun' ? '全流量经 TUN 接管' : '本地代理入口已就绪',
          powerClass: 'is-running',
          powerIcon: 'stop',
          disabled: false,
        };
      }
      if (s.status === 'connecting') {
        return {
          chips: [statusHeroChip('正在连接', 'is-connecting'), plainHeroChip(modeLabel), prof ? plainHeroChip(prof.name) : ''],
          title: '正在建立安全隧道…',
          sub: '目标 ' + (s.server || (prof && prof.server) || '—') + ' · ' + (s.strategyName || s.strategyId || configuredLabel) + (s.lastProbeError ? ' · 仍在重试' : ''),
          meta: [
            ['当前配置', s.profileName || (prof && prof.name) || '—', false],
            ['目标服务器', s.server || (prof && prof.server) || '—', true],
            ['等待时间', fmtUptime(s.uptimeSeconds), true],
          ],
          actionLabel: '取消连接',
          note: '自动选择可用策略',
          powerClass: 'is-running is-connecting',
          powerIcon: 'power',
          disabled: false,
        };
      }
      if (s.status === 'stopping') {
        return {
          chips: [statusHeroChip('正在断开', 'is-connecting'), plainHeroChip(modeLabel)],
          title: '正在安全断开…',
          sub: '正在释放隧道、恢复路由与系统代理设置。',
          meta: [
            ['当前配置', s.profileName || '—', false],
            ['目标服务器', s.server || '—', true],
            ['本地端口', String(s.localPort), true],
          ],
          actionLabel: '请稍候',
          note: '系统代理将在退出后恢复',
          powerClass: 'is-running is-connecting',
          powerIcon: 'power',
          disabled: true,
        };
      }
      if (s.status === 'error') {
        return {
          chips: [statusHeroChip('连接出错', 'is-error'), plainHeroChip(modeLabel), prof ? plainHeroChip(prof.name) : ''],
          title: '连接没有建立',
          sub: s.lastError || '核心进程已退出，请查看日志后重试。',
          meta: [
            ['当前配置', s.profileName || (prof && prof.name) || '—', false],
            ['服务器', s.server || (prof && prof.server) || '—', true],
            ['本地端口', String(s.localPort), true],
          ],
          actionLabel: '重试连接',
          note: '打开日志可查看详细原因',
          powerClass: '',
          powerIcon: 'refresh',
          disabled: false,
        };
      }
    }
    if (!s.profiles || !s.profiles.length) {
      return {
        chips: [statusHeroChip('未连接', ''), plainHeroChip('尚未配置')],
        title: '添加第一个 TiredVPN 配置',
        sub: '导入 tired:// 连接链接，或手动填写服务器与共享密钥。密钥使用 Windows DPAPI 加密，只保存在本机。',
        meta: [
          ['本地端口', String(s.localPort), true],
          ['代理入口', '混合 SOCKS5 / HTTP', false],
          ['策略引擎', '21 种内置策略', false],
        ],
        actionLabel: '添加配置',
        note: '约一分钟完成设置',
        powerClass: '',
        powerIcon: 'plus',
        disabled: false,
      };
    }
    return {
      chips: [statusHeroChip('未连接', ''), plainHeroChip(modeLabel), plainHeroChip('当前配置')],
      title: '准备连接 ' + (prof ? prof.name : 'TiredVPN'),
      sub: (prof ? prof.server : '') + ' · ' + configuredLabel + (prof && prof.coverHost ? ' · 伪装 ' + prof.coverHost : ''),
      meta: [
        ['本地端口', String(s.localPort), true],
        ['代理入口', 'SOCKS5 + HTTP', false],
        ['配置策略', configuredLabel, false],
      ],
      actionLabel: '立即连接',
      note: '点击开始 · 自动选择策略',
      powerClass: '',
      powerIcon: 'power',
      disabled: false,
    };
  }

  function updateHero(s, force) {
    const power = document.getElementById('hero-power');
    if (!power) return;
    const prof = activeProfile(s);
    const model = heroModel(s, prof);
    const signature = JSON.stringify(model) + '|' + s.mode + '|' + s.status + '|' + (s.exitIp || '');
    if (!force && !sigChanged('hero', signature)) return;
    setHtml('hero-chips', model.chips.filter(Boolean).join(''));
    setText('hero-title', model.title);
    setText('hero-sub', model.sub);
    setHtml('hero-meta', model.meta.map(([label, value, mono]) => heroMeta(label, value, mono)).join(''));
    power.className = 'power-button' + (model.powerClass ? ' ' + model.powerClass : '');
    power.innerHTML = icon(model.powerIcon);
    power.disabled = Boolean(model.disabled);
    power.setAttribute('aria-label', model.actionLabel + ' / ' + model.title);
    power.dataset.action = 'toggle-connection';
    setText('hero-action-label', model.actionLabel);
    setText('hero-action-note', model.note);
  }

  function updateSpeed(s) {
    const setups = [
      ['up', s.uploadRate, s.uploadBytes, state.history.up],
      ['down', s.downloadRate, s.downloadBytes, state.history.down],
    ];
    for (const [dir, rate, total, values] of setups) {
      const parts = fmtRateParts(rate);
      setText('speed-' + dir + '-value', parts.value);
      setText('speed-' + dir + '-unit', parts.unit);
      setText('total-' + dir, fmtBytes(total));
      drawSparkline(document.getElementById('spark-' + dir), values, dir);
    }
  }

  function updateQuickControls(s) {
    const sys = document.getElementById('switch-system-proxy');
    if (!sys) return;
    sys.setAttribute('aria-checked', String(Boolean(s.settings.autoSystemProxy)));
    let sysState = '不会修改系统代理';
    if (s.systemProxyActive) sysState = '已指向 127.0.0.1:' + s.localPort;
    else if (s.settings.autoSystemProxy) sysState = '连接后自动生效';
    setText('sysproxy-state', sysState);
    const sysStateEl = document.getElementById('sysproxy-state');
    if (sysStateEl) sysStateEl.classList.toggle('is-good', Boolean(s.systemProxyActive));
    setText('sysproxy-chip', s.systemProxyActive ? '已生效' : '自动');

    const tun = document.getElementById('switch-tun');
    if (tun) {
      tun.setAttribute('aria-checked', String(Boolean(s.settings.tunMode)));
      tun.disabled = Boolean(s.running);
      tun.title = s.running ? '断开连接后可切换 TUN 模式' : (s.runningAsAdmin ? '' : '启用 TUN 需要管理员权限');
    }
    let tunState = '当前使用本地代理';
    if (s.running && s.mode === 'tun') tunState = '全流量已被 TUN 接管';
    else if (s.settings.tunMode) tunState = s.runningAsAdmin ? '下次连接时启用全流量接管' : '需要管理员权限 · 重启后生效';
    else if (!s.runningAsAdmin) tunState = '需要管理员权限，可在设置中重启';
    setText('tun-state', tunState);
    const tunStateEl = document.getElementById('tun-state');
    if (tunStateEl) tunStateEl.classList.toggle('is-good', Boolean(s.running && s.mode === 'tun'));
    setText('tun-chip', s.runningAsAdmin ? '全局路由' : '需管理员');
    const tunChip = document.getElementById('tun-chip');
    if (tunChip) {
      tunChip.classList.toggle('red', !s.runningAsAdmin);
      tunChip.classList.toggle('accent', Boolean(s.runningAsAdmin));
    }

    setText('endpoint-socks', s.localSocksUrl || ('socks5://127.0.0.1:' + s.localPort));
    setText('endpoint-http', s.localHttpUrl || ('http://127.0.0.1:' + s.localPort));
    setText('port-scope-chip', s.settings.allowLan ? '局域网可见' : '仅本机');
    const scope = document.getElementById('port-scope-chip');
    if (scope) {
      scope.classList.toggle('red', Boolean(s.settings.allowLan));
      scope.classList.toggle('green', !s.settings.allowLan);
    }
  }

  function dashboardStrategies(s) {
    const metrics = (s.strategyMetrics || []).slice();
    if (metrics.length) {
      metrics.sort((a, b) => {
        if (a.id === s.strategyId) return -1;
        if (b.id === s.strategyId) return 1;
        return (b.success + b.failure) - (a.success + a.failure) || (b.confidence || 0) - (a.confidence || 0);
      });
      return { live: true, items: metrics.slice(0, 3) };
    }
    return {
      live: false,
      items: ['reality', 'http2_stego', 'websocket_padded'].map((id) => {
        const b = strategyById(id);
        return { id, name: b ? b.name : id, static: true };
      }),
    };
  }

  function updateDashStrategies(s, force) {
    const box = document.getElementById('dash-strategy-list');
    if (!box) return;
    const data = dashboardStrategies(s);
    if (!force && !sigChanged('dashStrategies', JSON.stringify([data.live, data.items]))) return;
    box.innerHTML = data.items.map((item, i) => {
      const [letters, tone] = strategyBadge(item.id, i);
      const hits = (item.success || 0) + (item.failure || 0);
      const latency = data.live ? (item.latencyMs > 0 ? Math.round(item.latencyMs) + ' ms' : '待测') : '内置 · 待测';
      const bar = data.live
        ? '<div class="confidence-track" title="置信度"><span class="confidence-fill" style="width:' + Math.max(4, Math.min(100, Math.round((item.confidence || 0) * 100))) + '%"></span></div>'
        : '';
      const sub = data.live ? (hits > 0 ? item.id + ' · ' + item.success + ' 成功 / ' + item.failure + ' 失败' : item.id) : item.id + ' · 连接后显示实时数据';
      return '<div class="strategy-mini">' +
        '<span class="strategy-badge ' + tone + '">' + esc(letters) + '</span>' +
        '<div class="strategy-mini-copy"><div class="strategy-mini-name">' + esc(item.name || item.id) + '</div><div class="strategy-mini-id">' + esc(sub) + '</div></div>' +
        '<div class="strategy-mini-stats"><div class="strategy-mini-latency">' + esc(latency) + '</div>' + bar + '</div>' +
        '</div>';
    }).join('');
  }

  function updateDashLogs(force) {
    const box = document.getElementById('dash-logs');
    if (!box) return;
    const recent = state.logs.slice(-4).reverse();
    const signature = JSON.stringify(recent.map((l) => [l.seq, l.level, l.message, l.time]));
    if (!force && !sigChanged('dashLogs', signature)) return;
    if (!recent.length) {
      box.innerHTML = '<div class="empty-inline"><span class="empty-icon">' + icon('terminal') + '</span><strong>还没有日志</strong><p>连接后，这里会出现隧道建立、策略切换和恢复过程。</p></div>';
      return;
    }
    box.innerHTML = recent.map((entry) => {
      const level = String(entry.level || 'info').toLowerCase();
      return '<div class="mini-log ' + esc(level) + '"><span class="mini-log-time">' + esc(fmtClock(entry.time)) + '</span><span class="mini-log-level"></span><span class="mini-log-msg">' + esc(entry.message) + '</span></div>';
    }).join('');
  }

  function updateDashboard(s, opts) {
    if (!document.getElementById('hero-power')) return;
    const force = Boolean(opts && opts.force);
    updateHero(s, force);
    updateQuickControls(s);
    updateSpeed(s);
    updateDashStrategies(s, force);
    updateDashLogs(force);
  }

  // -----------------------------------------------------------------------
  // Profiles
  // -----------------------------------------------------------------------

  function renderProfilesShell() {
    return `
      <div class="page-inner enter" id="profiles-inner">
        <div class="page-head">
          <div>
            <h2>连接配置</h2>
            <p>每套配置对应一台 TiredVPN 服务器。共享密钥只保存在本机，并使用 Windows DPAPI 以当前用户身份加密。</p>
          </div>
          <div class="page-actions">
            <button class="btn" type="button" data-action="open-import-modal">${icon('link')}导入连接链接</button>
            <button class="btn btn-primary" type="button" data-action="open-profile-modal">${icon('plus')}新建配置</button>
          </div>
        </div>
        <div id="profiles-body"></div>
      </div>`;
  }

  function profileChips(p) {
    const chips = [
      '<span class="chip accent">' + esc(friendlyStrategy(p.strategy)) + '</span>',
    ];
    if (p.quic) chips.push('<span class="chip indigo">QUIC</span>');
    if (p.preferIpv6) chips.push('<span class="chip">IPv6 优先</span>');
    if (p.fallback) chips.push('<span class="chip green">自动回退</span>');
    if (!p.secretSet) chips.push('<span class="chip red">缺少密钥</span>');
    return chips.join('');
  }

  function renderProfilesBody(s) {
    const list = s.profiles || [];
    if (!list.length) {
      return `
        <div class="empty-state">
          <div class="empty-art">${icon('shield')}</div>
          <h3>还没有 TiredVPN 配置</h3>
          <p>你可以粘贴一条 <code>tired://</code> 连接链接，或手动填写服务器地址、端口和共享密钥。配置只保存在本机，密钥会加密存储，不会发送到任何第三方服务。</p>
          <div class="empty-actions">
            <button class="btn btn-primary" type="button" data-action="open-import-modal">${icon('link')}导入连接链接</button>
            <button class="btn" type="button" data-action="open-profile-modal">${icon('plus')}手动新建配置</button>
          </div>
        </div>`;
    }
    return '<div class="profiles-grid">' + list.map((p) => {
      const selected = p.id === s.selectedProfileId;
      const inUse = s.running && s.profileId === p.id;
      const initial = Array.from(String(p.name || 'T').trim())[0] || 'T';
      const sni = (p.sni || []).length ? p.sni.join(', ') : '默认域名池';
      const pref = (p.preferIpv6 ? '优先 IPv6' : '优先 IPv4') + (p.fallbackV4 ? ' · 可回退' : '');
      const useDisabled = selected || (s.running && p.id !== s.profileId);
      const useTitle = selected ? '已是当前配置' : (s.running ? '断开连接后才能切换配置' : '设为当前配置');
      return `
        <article class="profile-card${selected ? ' is-selected' : ''}">
          <div class="profile-top">
            <span class="profile-avatar">${esc(initial.toUpperCase())}</span>
            <div class="profile-name-block">
              <div class="profile-name"><span class="profile-name-text">${esc(p.name)}</span>${inUse ? '<span class="chip green">使用中</span>' : (selected ? '<span class="chip accent">当前</span>' : '')}</div>
              <div class="profile-server">${esc(p.server)}</div>
            </div>
          </div>
          <div class="profile-chips">${profileChips(p)}</div>
          <div class="profile-details">
            <div><span class="profile-detail-label">伪装域名</span><span class="profile-detail-value">${esc(p.coverHost || '默认')}</span></div>
            <div><span class="profile-detail-label">REALITY SNI</span><span class="profile-detail-value">${esc(sni)}</span></div>
            <div><span class="profile-detail-label">传输偏好</span><span class="profile-detail-value">${esc(pref)}</span></div>
            <div><span class="profile-detail-label">最近更新</span><span class="profile-detail-value">${esc(fmtDate(p.updatedAt))}</span></div>
          </div>
          <div class="profile-actions">
            <button class="btn btn-sm use-btn${selected ? '' : ' btn-primary'}" type="button" data-action="select-profile" data-id="${esc(p.id)}" ${useDisabled ? 'disabled' : ''} title="${esc(useTitle)}">${selected ? icon('check') + '已选为当前' : '设为当前'}</button>
            <button class="icon-button-sm" type="button" data-action="copy-url" data-id="${esc(p.id)}" title="复制连接链接" aria-label="复制连接链接">${icon('link')}</button>
            <button class="icon-button-sm" type="button" data-action="open-profile-modal" data-id="${esc(p.id)}" title="编辑配置" aria-label="编辑配置">${icon('edit')}</button>
            <button class="icon-button-sm" type="button" data-action="delete-profile" data-id="${esc(p.id)}" title="删除配置" aria-label="删除配置">${icon('trash')}</button>
          </div>
        </article>`;
    }).join('') + '</div>';
  }

  function updateProfiles(s, opts) {
    const body = document.getElementById('profiles-body');
    if (!body) return;
    const signature = JSON.stringify({
      p: s.profiles,
      selected: s.selectedProfileId,
      running: s.running,
      pid: s.profileId,
      mode: s.mode,
    });
    if (!(opts && opts.force) && !sigChanged('profiles', signature)) return;
    body.innerHTML = renderProfilesBody(s);
  }

  function formSwitchRow(name, title, desc, checked, disabled) {
    return `<div class="switch-row"><div><strong>${esc(title)}</strong><small>${esc(desc)}</small></div><div class="switch-wrap"><button type="button" class="switch is-small" role="switch" aria-checked="${checked ? 'true' : 'false'}" data-switch="${esc(name)}" data-form-control="1" aria-label="${esc(title)}" ${disabled ? 'disabled' : ''}></button><input type="hidden" name="${esc(name)}" value="${checked ? 'true' : 'false'}"></div></div>`;
  }

  function openProfileModal(id) {
    const s = state.current;
    const existing = id ? (s.profiles || []).find((p) => p.id === id) : null;
    const p = existing || {
      name: '',
      server: '',
      coverHost: '',
      sni: [],
      strategy: 'auto',
      fallback: true,
      quic: false,
      preferIpv6: true,
      fallbackV4: true,
      rtt: false,
      tlsFingerprint: '',
      secretSet: false,
    };
    const isEdit = Boolean(existing);
    const datalist = [...BUILTIN_STRATEGIES, ...EXTRA_STRATEGIES].map((item) => `<option value="${esc(item.id)}">${esc(item.name)}</option>`).join('');
    const html = `
      <div class="modal-backdrop">
      <div class="modal modal-wide" role="dialog" aria-modal="true" aria-labelledby="profile-modal-title">
        <form id="profile-form" data-id="${esc(id || '')}" autocomplete="off" novalidate>
          <div class="modal-head">
            <div>
              <h3 class="modal-title" id="profile-modal-title">${isEdit ? '编辑配置' : '新建配置'}</h3>
              <p class="modal-desc">${isEdit ? '修改会在下次连接时生效。出于安全考虑，已保存的密钥不会回显。' : '这些字段对应 TiredVPN 的原生客户端参数；不确定时保留默认值即可。'}</p>
            </div>
            <button type="button" class="icon-button" data-action="modal-close" aria-label="关闭">${icon('x')}</button>
          </div>
          <div class="modal-body">
            <div class="form-grid">
              <div class="form-section-label">连接信息</div>
              <div class="field">
                <label for="profile-name">名称 <span class="optional">可选</span></label>
                <input class="input" id="profile-name" name="name" value="${esc(p.name)}" placeholder="例如：东京节点" maxlength="64">
              </div>
              <div class="field">
                <label for="profile-server">服务器地址 <span class="optional">host:port</span></label>
                <input class="input" id="profile-server" name="server" value="${esc(p.server)}" placeholder="vpn.example.com:443" spellcheck="false" required>
              </div>
              <div class="field span-2">
                <label for="profile-secret">共享密钥 <span class="optional">${isEdit ? '留空则保持原密钥' : '必填'}</span></label>
                <div class="input-wrap">
                  <input class="input" id="profile-secret" name="secret" type="password" placeholder="${isEdit ? '已保存 · 输入新密钥可替换' : '与服务端 -secret 相同的共享密钥'}" autocomplete="new-password" spellcheck="false">
                  <button class="icon-button-sm input-action" type="button" data-action="toggle-secret" aria-label="显示或隐藏密钥">${icon('eye')}</button>
                </div>
                <small>密钥只写入本机配置并使用 Windows DPAPI 加密；编辑时不会把旧密钥发给页面。</small>
              </div>
              <div class="form-section-label">协议与伪装</div>
              <div class="field">
                <label for="profile-cover">伪装域名（cover）</label>
                <input class="input" id="profile-cover" name="coverHost" value="${esc(p.coverHost)}" placeholder="api.googleapis.com" spellcheck="false">
              </div>
              <div class="field">
                <label for="profile-strategy">策略</label>
                <input class="input" id="profile-strategy" name="strategy" value="${esc(p.strategy)}" list="strategy-datalist" placeholder="auto" spellcheck="false">
                <datalist id="strategy-datalist">${datalist}</datalist>
              </div>
              <div class="field span-2">
                <label for="profile-sni">REALITY SNI 列表 <span class="optional">逗号分隔，可留空</span></label>
                <input class="input" id="profile-sni" name="sni" value="${esc((p.sni || []).join(', '))}" placeholder="www.cloudflare.com, www.microsoft.com" spellcheck="false">
                <small>SNI 的域名必须与服务端伪装配置及你的 SNI 分流规则一致；使用 REALITY 时尤其要确认。</small>
              </div>
              <div class="field span-2">
                <label for="profile-fingerprint">TLS 指纹 <span class="optional">可选</span></label>
                <input class="input" id="profile-fingerprint" name="tlsFingerprint" value="${esc(p.tlsFingerprint || '')}" placeholder="留空使用核心默认 uTLS 指纹" spellcheck="false">
              </div>
              <div class="form-section-label">传输选项</div>
              <div class="switch-list">
                ${formSwitchRow('fallback', '自动回退', '策略失败时允许会话内切换', p.fallback, false)}
                ${formSwitchRow('quic', '启用 QUIC', '把 QUIC 传输加入候选策略', p.quic, false)}
                ${formSwitchRow('preferIpv6', '优先 IPv6', '有 IPv6 出口时优先使用', p.preferIpv6, false)}
                ${formSwitchRow('fallbackV4', 'IPv4 回退', 'IPv6 不可用时回退 IPv4', p.fallbackV4, false)}
                ${formSwitchRow('rtt', 'RTT 混淆', '隐藏代理流量的时序特征', p.rtt, false)}
              </div>
            </div>
            <div class="modal-error" id="profile-form-error" role="alert"></div>
          </div>
          <div class="modal-foot">
            <span class="foot-note">所有参数均对应 TiredVPN 客户端原生选项</span>
            <button class="btn" type="button" data-action="modal-close">取消</button>
            <button class="btn btn-primary" type="submit" data-action="submit-profile-form">${isEdit ? '保存修改' : '添加配置'}</button>
          </div>
        </form>
      </div>
      </div>`;
    openModal(html);
  }

  function openImportModal() {
    openModal(`
      <div class="modal-backdrop">
      <div class="modal" role="dialog" aria-modal="true" aria-labelledby="import-modal-title">
        <form id="import-form" autocomplete="off" novalidate>
          <div class="modal-head">
            <div>
              <h3 class="modal-title" id="import-modal-title">导入连接链接</h3>
              <p class="modal-desc">支持 TiredVPN 生成的 <code>tired://</code> 或 <code>tiredvpn://</code> 链接，例如从 <code>admin qr</code> 或旧 WSL 配置中拿到的链接。</p>
            </div>
            <button type="button" class="icon-button" data-action="modal-close" aria-label="关闭">${icon('x')}</button>
          </div>
          <div class="modal-body">
            <div class="field">
              <label for="import-url">连接链接</label>
              <textarea class="input" id="import-url" name="url" placeholder="tired://vpn.example.com:443?secret=…&amp;strategy=reality&amp;cover=www.cloudflare.com&amp;sni=www.cloudflare.com" spellcheck="false" required></textarea>
              <small>链接中的 secret 会保存为本机配置的加密密钥；不要把这个链接发给不可信的人。</small>
            </div>
            <div class="callout info" style="margin-top:14px">${icon('info')}<div>解析只在本机进行，不会请求链接里的服务器。导入后你可以继续编辑伪装域名、SNI 等参数。</div></div>
            <div class="modal-error" id="import-form-error" role="alert"></div>
          </div>
          <div class="modal-foot">
            <button class="btn" type="button" data-action="modal-close">取消</button>
            <button class="btn btn-primary" type="submit" data-action="submit-import-form">${icon('link')}导入配置</button>
          </div>
        </form>
      </div>
      </div>`);
  }

  async function submitProfileForm(form) {
    const id = form.dataset.id || '';
    const fd = new FormData(form);
    const input = {
      name: String(fd.get('name') || '').trim(),
      server: String(fd.get('server') || '').trim(),
      secret: String(fd.get('secret') || '').trim(),
      coverHost: String(fd.get('coverHost') || '').trim(),
      sni: String(fd.get('sni') || '').split(/[,\n]/).map((v) => v.trim()).filter(Boolean),
      strategy: String(fd.get('strategy') || 'auto').trim() || 'auto',
      fallback: fd.get('fallback') === 'true',
      quic: fd.get('quic') === 'true',
      preferIpv6: fd.get('preferIpv6') === 'true',
      fallbackV4: fd.get('fallbackV4') === 'true',
      rtt: fd.get('rtt') === 'true',
      tlsFingerprint: String(fd.get('tlsFingerprint') || '').trim(),
    };
    const errEl = document.getElementById('profile-form-error');
    const submit = form.querySelector('button[type="submit"]');
    if (submit) submit.disabled = true;
    if (errEl) errEl.classList.remove('is-visible');
    try {
      const saved = id ? await api.UpdateProfile(id, input) : await api.AddProfile(input);
      closeModal();
      toast(id ? '配置已更新' : '已添加配置「' + (saved.name || input.name || '新配置') + '」', 'success');
      await refreshState(true);
    } catch (err) {
      if (errEl) {
        errEl.textContent = errorText(err);
        errEl.classList.add('is-visible');
      }
    } finally {
      if (submit && document.body.contains(submit)) submit.disabled = false;
    }
  }

  async function submitImportForm(form) {
    const raw = String((new FormData(form)).get('url') || '').trim();
    const errEl = document.getElementById('import-form-error');
    const submit = form.querySelector('button[type="submit"]');
    if (submit) submit.disabled = true;
    if (errEl) errEl.classList.remove('is-visible');
    try {
      if (!raw) throw new Error('请粘贴 TiredVPN 连接链接');
      const saved = await api.ImportConnectionURL(raw);
      closeModal();
      toast('已导入配置「' + (saved.name || '新配置') + '」', 'success');
      await refreshState(true);
    } catch (err) {
      if (errEl) {
        errEl.textContent = errorText(err);
        errEl.classList.add('is-visible');
      }
    } finally {
      if (submit && document.body.contains(submit)) submit.disabled = false;
    }
  }

  async function selectProfile(id) {
    try {
      await api.SelectProfile(id);
      const p = (state.current.profiles || []).find((x) => x.id === id);
      toast('已切换到配置「' + (p ? p.name : id) + '」', 'success');
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  function askDeleteProfile(id) {
    const p = (state.current.profiles || []).find((x) => x.id === id);
    if (!p) return;
    openConfirm({
      title: '删除配置「' + p.name + '」？',
      desc: '这会移除本机保存的服务器地址、伪装参数和加密密钥，且无法撤销。',
      confirmLabel: '删除配置',
      danger: true,
      onConfirm: async () => {
        await api.DeleteProfile(id);
        closeModal();
        toast('已删除配置「' + p.name + '」', 'success');
        await refreshState(true);
      },
    });
  }

  async function copyConnectionUrl(id) {
    try {
      const url = await api.ExportConnectionURL(id);
      await copyToClipboard(url);
      toast('连接链接已复制（包含共享密钥，请妥善保管）', 'success');
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  // -----------------------------------------------------------------------
  // Strategy / proxies page
  // -----------------------------------------------------------------------

  function renderProxiesShell() {
    return '<div class="page-inner enter" id="proxies-inner"><div id="proxies-body"></div></div>';
  }

  function mergedStrategies(s) {
    const byId = {};
    for (const m of (s.strategyMetrics || [])) byId[m.id] = m;
    const rows = BUILTIN_STRATEGIES.map((b) => ({ id: b.id, name: b.name, desc: b.desc, metric: byId[b.id] || null }));
    for (const m of (s.strategyMetrics || [])) {
      if (!rows.some((r) => r.id === m.id)) rows.push({ id: m.id, name: m.name || m.id, desc: '由核心报告的额外策略', metric: m });
    }
    return rows;
  }

  function renderProxiesBody(s) {
    const prof = selectedProfile(s);
    const configured = (prof && prof.strategy) || 'auto';
    const currentMetric = (s.strategyMetrics || []).find((m) => m.id === s.strategyId) || null;
    const currentName = s.strategyName || (currentMetric && currentMetric.name) || (s.running ? '自动选择中…' : friendlyStrategy(configured));
    const currentId = s.strategyId || (configured === 'auto' ? 'auto · 自适应' : configured);
    const latency = currentMetric && currentMetric.latencyMs > 0 ? Math.round(currentMetric.latencyMs) + ' ms' : '—';
    const success = currentMetric ? String(currentMetric.success) : '—';
    const failure = currentMetric ? String(currentMetric.failure) : '—';
    const confidence = currentMetric ? Math.round((currentMetric.confidence || 0) * 100) + '%' : '—';
    const rows = mergedStrategies(s);
    const table = rows.map((row, index) => {
      const m = row.metric;
      const [letters, tone] = strategyBadge(row.id, index);
      const hits = m ? (m.success || 0) + (m.failure || 0) : 0;
      const status = !m ? '<span class="chip">内置 · 待测</span>'
        : m.available ? '<span class="chip green">已测通</span>'
          : (hits > 0 ? '<span class="chip accent">重测中</span>' : '<span class="chip">待测</span>');
      const lat = m && m.latencyMs > 0 ? (m.latencyMs < 1 ? '<1 ms' : Math.round(m.latencyMs) + ' ms') : '—';
      const successRate = m && hits > 0 ? Math.round((m.success / hits) * 100) + '%' : '—';
      const conf = m ? '<div class="table-confidence"><div class="confidence-track"><span class="confidence-fill" style="width:' + Math.max(4, Math.min(100, Math.round((m.confidence || 0) * 100))) + '%"></span></div><span class="table-number">' + Math.round((m.confidence || 0) * 100) + '%</span></div>' : '<span class="table-muted">—</span>';
      const stateText = m ? (m.state === 'open' ? '熔断' : m.state === 'half-open' ? '半开' : '正常') : '—';
      return `<tr>
        <td><div class="strategy-cell"><span class="strategy-badge ${tone}">${esc(letters)}</span><div><div class="strategy-cell-name" title="${esc(row.desc)}">${esc(m && m.name ? m.name : row.name)}</div><div class="strategy-cell-id">${esc(row.id)}</div></div></div></td>
        <td>${status}</td>
        <td><span class="table-number">${esc(lat)}</span></td>
        <td><span class="table-number">${esc(successRate)}</span></td>
        <td>${conf}</td>
        <td><span class="table-muted">${esc(stateText)}</span></td>
      </tr>`;
    }).join('');
    return `
      <div class="metrics-overview">
        <article class="card current-strategy">
          <div class="strategy-label">${s.running && s.status === 'connected' ? '当前生效策略' : '当前配置策略'}</div>
          <h2>${esc(currentName)}</h2>
          <div class="strategy-id-large">${esc(currentId)}</div>
          <div class="strategy-stat-row">
            <div><span class="strategy-stat-label">延迟</span><span class="strategy-stat-value">${esc(latency)}</span></div>
            <div><span class="strategy-stat-label">成功</span><span class="strategy-stat-value">${esc(success)}</span></div>
            <div><span class="strategy-stat-label">失败</span><span class="strategy-stat-value">${esc(failure)}</span></div>
            <div><span class="strategy-stat-label">置信度</span><span class="strategy-stat-value">${esc(confidence)}</span></div>
          </div>
          <div style="margin-top:17px">
            ${prof ? `<button class="btn btn-sm" type="button" data-action="open-profile-modal" data-id="${esc(prof.id)}">${icon('edit')}调整配置策略</button>` : ''}
          </div>
        </article>
        <article class="card card-pad">
          <div class="card-head"><div><h3 class="card-title">本地代理入口</h3><p class="card-sub">TiredVPN 只有一条自适应隧道，没有 FlClash 的规则 / 全局分流</p></div></div>
          <div class="endpoint-cards">
            <div class="endpoint-card"><span class="endpoint-kind">SOCKS5</span><code>${esc(s.localSocksUrl || 'socks5://127.0.0.1:' + s.localPort)}</code><button class="icon-button-sm" type="button" data-copy-target="proxy-socks" title="复制">${icon('copy')}</button></div>
            <div class="endpoint-card"><span class="endpoint-kind">HTTP</span><code>${esc(s.localHttpUrl || 'http://127.0.0.1:' + s.localPort)}</code><button class="icon-button-sm" type="button" data-copy-target="proxy-http" title="复制">${icon('copy')}</button></div>
          </div>
          <span class="sr-only" id="proxy-socks">${esc(s.localSocksUrl || ('socks5://127.0.0.1:' + s.localPort))}</span>
          <span class="sr-only" id="proxy-http">${esc(s.localHttpUrl || ('http://127.0.0.1:' + s.localPort))}</span>
          <div class="callout info" style="margin-top:14px">${icon('info')}<div>内核会在连接时探测策略并按延迟与可靠性排序；如果想固定一条策略，请在上面的配置里填写策略 ID（例如 <code>reality</code>）。</div></div>
        </article>
      </div>
      <article class="card table-card">
        <div class="card-head" style="padding:20px 22px 0">
          <div><h3 class="card-title">策略引擎</h3><p class="card-sub">21 种内置策略 · 连接并产生流量后显示实时数据</p></div>
          <span class="chip indigo">自适应</span>
        </div>
        <div class="table-scroll">
          <table class="strategy-table">
            <thead><tr><th>策略</th><th>状态</th><th>延迟</th><th>成功率</th><th>置信度</th><th>熔断</th></tr></thead>
            <tbody>${table}</tbody>
          </table>
        </div>
      </article>
      <div class="tips-grid">
        <article class="card tip-card"><span class="tip-icon accent">${icon('search')}</span><h4>自动探测</h4><p>连接时按当前网络实际测试每个传输策略，按延迟与可靠性排序，而不是写死一条路径。</p></article>
        <article class="card tip-card"><span class="tip-icon indigo">${icon('shield')}</span><h4>熔断与恢复</h4><p>连续失败的策略会被暂停，等待冷却后进入半开状态重试，避免持续撞同一堵墙。</p></article>
        <article class="card tip-card"><span class="tip-icon green">${icon('refresh')}</span><h4>会话内回退</h4><p>周期性重新探测，找到更合适的策略时迁移到新会话；你也可以在配置里关闭回退。</p></article>
      </div>`;
  }

  function updateProxies(s, opts) {
    const body = document.getElementById('proxies-body');
    if (!body) return;
    const signature = JSON.stringify({
      m: s.strategyMetrics,
      id: s.strategyId,
      name: s.strategyName,
      running: s.running,
      status: s.status,
      sp: s.selectedProfileId,
      p: (s.profiles || []).map((p) => [p.id, p.name, p.strategy]),
      ls: s.localSocksUrl,
      lh: s.localHttpUrl,
    });
    if (!(opts && opts.force) && !sigChanged('proxies', signature)) return;
    body.innerHTML = renderProxiesBody(s);
  }

  // -----------------------------------------------------------------------
  // Connections / traffic page
  // -----------------------------------------------------------------------

  function renderConnectionsShell() {
    const tile = (id, label, iconName, subId) => `
      <article class="stat-tile">
        <div class="stat-tile-label">${icon(iconName)}${label}</div>
        <div class="stat-tile-value" id="${id}">—</div>
        <div class="stat-tile-sub" id="${subId}"></div>
      </article>`;
    return `
      <div class="page-inner enter" id="connections-inner">
        <div class="stat-tiles">
          ${tile('stat-active', '活动连接', 'activity', 'stat-active-sub')}
          ${tile('stat-total', '累计连接', 'wifi', 'stat-total-sub')}
          ${tile('stat-failed', '失败连接', 'alert', 'stat-failed-sub')}
          ${tile('stat-throughput', '实时吞吐', 'download', 'stat-throughput-sub')}
        </div>
        <div class="connections-grid">
          <article class="card traffic-chart-card">
            <div class="card-head">
              <div><h3 class="card-title">实时流量</h3><p class="card-sub">最近约 40 秒的上传与下载速率</p></div>
              <div class="chart-legend">
                <span class="legend-item"><span class="legend-dot" style="--spark:var(--accent)"></span>上传</span>
                <span class="legend-item"><span class="legend-dot" style="--spark:var(--blue)"></span>下载</span>
              </div>
            </div>
            <div class="traffic-chart" id="traffic-chart"></div>
          </article>
          <article class="card exit-card">
            <div class="card-head"><div><h3 class="card-title">出口 IP</h3><p class="card-sub">通过本地代理向外部地址探测到的出口</p></div></div>
            <div class="exit-ip-block">
              <span class="exit-ip-label">Exit address</span>
              <span class="exit-ip" id="exit-ip-value">—</span>
              <div class="exit-ip-actions">
                <span class="exit-ip-note" id="exit-ip-note"></span>
                <span style="display:flex;gap:5px">
                  <button class="icon-button-sm" id="copy-exit" type="button" data-copy-target="exit-ip-value" title="复制出口 IP" aria-label="复制出口 IP">${icon('copy')}</button>
                  <button class="icon-button-sm" id="refresh-exit" type="button" data-action="refresh-exit" title="重新探测出口 IP" aria-label="重新探测出口 IP">${icon('refresh')}</button>
                </span>
              </div>
            </div>
            <div class="kv-list">
              <div class="kv-row"><span>连接状态</span><strong id="conn-kv-status">—</strong></div>
              <div class="kv-row"><span>当前配置</span><strong id="conn-kv-profile">—</strong></div>
              <div class="kv-row"><span>服务器</span><strong id="conn-kv-server" class="mono">—</strong></div>
              <div class="kv-row"><span>生效策略</span><strong id="conn-kv-strategy">—</strong></div>
              <div class="kv-row"><span>运行时间</span><strong id="conn-kv-uptime" class="mono">—</strong></div>
              <div class="kv-row"><span>连接模式</span><strong id="conn-kv-mode">—</strong></div>
            </div>
          </article>
        </div>
        <div class="callout info" style="margin-top:16px">${icon('info')}<div>TiredVPN 核心只暴露聚合连接指标，不提供单条连接的五元组，因此这里不会编造连接列表。更细的连接事件请查看日志。</div></div>
      </div>`;
  }

  function updateConnections(s, opts) {
    const active = document.getElementById('stat-active');
    if (!active) return;
    setText('stat-active', String(s.activeConnections || 0));
    setText('stat-active-sub', s.connected ? '实时转发中的会话' : '连接建立后开始统计');
    setText('stat-total', String(s.totalConnections || 0));
    setText('stat-total-sub', '本会话累计接入');
    setText('stat-failed', String(s.failedConnections || 0));
    setText('stat-failed-sub', s.failedConnections > 0 ? '可在日志中查看原因' : '尚无失败请求');
    setText('stat-throughput', fmtRate((s.uploadRate || 0) + (s.downloadRate || 0)));
    setText('stat-throughput-sub', '↑ ' + fmtRate(s.uploadRate) + ' · ↓ ' + fmtRate(s.downloadRate));

    setText('exit-ip-value', s.exitIp || (s.connected ? '正在探测…' : '—'));
    let note = '连接后通过本地代理探测出口 IP';
    if (s.connected) note = s.exitIp ? '已确认出口地址' : '正在确认流量出口…';
    else if (s.status === 'connecting') note = '等待隧道建立后自动探测';
    else if (s.status === 'error') note = '连接失败，暂无出口信息';
    if (s.lastProbeError) note = '最近一次探测失败，正在重试';
    setText('exit-ip-note', note);
    const copyExit = document.getElementById('copy-exit');
    if (copyExit) {
      copyExit.disabled = !s.exitIp;
      copyExit.title = s.exitIp ? '复制出口 IP' : '连接后可用';
    }
    setText('conn-kv-status', statusLabel(s.status));
    setText('conn-kv-profile', s.profileName || (selectedProfile(s) && selectedProfile(s).name) || '—');
    setText('conn-kv-server', s.server || '—');
    setText('conn-kv-strategy', s.strategyName || s.strategyId || '—');
    setText('conn-kv-uptime', fmtUptime(s.uptimeSeconds));
    setText('conn-kv-mode', (s.mode === 'tun' ? 'TUN 全流量' : '本地代理') + (s.systemProxyActive ? ' + 系统代理' : ''));
    drawTrafficChart();
  }

  // -----------------------------------------------------------------------
  // Logs
  // -----------------------------------------------------------------------

  function renderLogsShell() {
    const levelOptions = [['all', '全部级别'], ['info', 'INFO'], ['warn', 'WARN'], ['error', 'ERROR'], ['debug', 'DEBUG']]
      .map(([value, label]) => `<option value="${value}" ${state.logLevel === value ? 'selected' : ''}>${label}</option>`).join('');
    return `
      <div class="page-inner enter" id="logs-inner">
        <div class="logs-toolbar">
          <div class="logs-search">${icon('search')}<input class="input" id="log-search" type="search" placeholder="搜索日志内容…" autocomplete="off" spellcheck="false" value="${esc(state.logQuery)}" aria-label="搜索日志"></div>
          <select class="input logs-level-select" id="log-level" aria-label="日志级别">${levelOptions}</select>
          <div class="logs-toolbar-spacer"></div>
          <label class="logs-auto"><span>自动滚动</span><button class="switch is-small" id="log-auto-switch" type="button" role="switch" aria-checked="${state.logsAuto ? 'true' : 'false'}" data-switch="logAuto" aria-label="日志自动滚动"></button></label>
          <button class="btn btn-sm btn-ghost" type="button" data-action="export-logs">${icon('download')}导出</button>
          <button class="btn btn-sm btn-ghost" type="button" data-action="clear-logs">${icon('trash')}清空</button>
        </div>
        <div class="card logs-card">
          <div class="logs-head"><span id="log-count-label">0 条日志</span><span>logs/tiredvpn.log · 界面保留最近 800 条</span></div>
          <div class="logs-scroll" id="logs-scroll" tabindex="0" aria-label="日志列表"></div>
        </div>
        <p class="logs-footnote">日志可能包含服务器地址和连接目标域名；分享前请检查隐私信息。更完整的本机日志保存在数据目录下的 <code>logs/tiredvpn.log</code>。</p>
      </div>`;
  }

  function filteredLogs() {
    const query = state.logQuery.trim().toLowerCase();
    const level = state.logLevel;
    return state.logs.filter((entry) => {
      if (level !== 'all' && String(entry.level).toLowerCase() !== level) return false;
      if (query && !String(entry.message).toLowerCase().includes(query)) return false;
      return true;
    });
  }

  function updateLogsPage(s, opts) {
    const scroller = document.getElementById('logs-scroll');
    if (!scroller || !s) return;
    const items = filteredLogs();
    const key = [state.logsSeq, state.logQuery, state.logLevel, items.length, items.length ? items[items.length - 1].seq : 0].join('|');
    if (!(opts && opts.force) && key === state.logsKey) return;
    state.logsKey = key;
    setText('log-count-label', '显示 ' + items.length + ' / ' + state.logs.length + ' 条 · 共 ' + (s.logCount || 0) + ' 条事件');
    if (!items.length) {
      const empty = state.logs.length ? '没有匹配当前筛选条件的日志' : '还没有日志';
      scroller.innerHTML = '<div class="empty-inline"><span class="empty-icon">' + icon('terminal') + '</span><strong>' + empty + '</strong><p>连接或切换策略后，核心的事件会出现在这里。</p></div>';
      return;
    }
    scroller.innerHTML = items.map((entry) => {
      const level = String(entry.level || 'info').toLowerCase();
      const short = { debug: 'DEBUG', info: 'INFO', warn: 'WARN', error: 'ERROR' }[level] || 'INFO';
      return '<div class="log-row ' + esc(level) + '"><span class="log-time">' + esc(fmtClock(entry.time)) + '</span><span class="log-level">' + short + '</span><span class="log-message">' + esc(entry.message) + '</span></div>';
    }).join('');
    if (state.logsAuto) scroller.scrollTop = scroller.scrollHeight;
  }

  async function refreshLogs(force) {
    if (!api) return;
    try {
      const logs = await api.GetLogs();
      state.logs = Array.isArray(logs) ? logs : [];
      if (state.current) state.logsSeq = state.current.logCount;
      if (state.route === 'logs') updateLogsPage(state.current, { force: Boolean(force) });
      else if (state.route === 'dashboard') updateDashLogs(true);
    } catch (err) {
      if (force) toast('读取日志失败：' + errorText(err), 'error');
    }
  }

  async function exportLogs() {
    try {
      const path = await api.ExportLogs();
      if (path) toast('日志已导出：' + path, 'success');
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  function askClearLogs() {
    openConfirm({
      title: '清空界面日志？',
      desc: '这只清空应用内的日志缓存，磁盘上的 logs/tiredvpn.log 文件仍会保留。',
      confirmLabel: '清空日志',
      danger: true,
      onConfirm: async () => {
        await api.ClearLogs();
        state.logs = [];
        state.logsSeq = -1;
        state.logsKey = '';
        closeModal();
        toast('界面日志已清空', 'success');
        await refreshState(true);
        await refreshLogs(true);
      },
    });
  }

  // -----------------------------------------------------------------------
  // Settings
  // -----------------------------------------------------------------------

  function settingsFormShell(s) {
    const st = s.settings;
    const locked = Boolean(s.running);
    const lockTitle = locked ? ' title="断开连接后可修改"' : '';
    const inputDisabled = locked ? ' disabled' : '';
    const switchDisabled = locked;
    const switchRow = (name, title, desc, checked, disabled) => formSwitchRow(name, title, desc, checked, disabled);
    return `
      <div class="page-inner enter" id="settings-inner">
        <div class="page-head">
          <div>
            <h2>连接偏好与系统集成</h2>
            <p>调整本地代理端口、TUN 行为和外观。涉及监听端口或 TUN 的选项在断开连接后才能修改；其余设置保存后立即生效。</p>
          </div>
        </div>
        <form id="settings-form" autocomplete="off" novalidate>
          <div class="settings-bar">
            <div class="settings-bar-note">${icon('info')}<span>${locked ? '连接进行中：端口与 TUN 选项已锁定，断开后可修改。' : '修改后点击“保存设置”生效。'}</span></div>
            <div class="settings-bar-actions">
              <button class="btn btn-ghost btn-sm" type="button" data-action="reset-settings">还原</button>
              <button class="btn btn-primary btn-sm" id="settings-save" type="submit" data-action="save-settings" disabled>${icon('check')}保存设置</button>
            </div>
          </div>
          <div class="settings-layout">
            <div class="settings-column">
              <section class="card settings-card">
                <h3 class="settings-heading"><span class="settings-heading-icon">${icon('wifi')}</span>网络与本地代理</h3>
                <div class="setting-row">
                  <div class="setting-copy"><h4>本地混合端口</h4><p>SOCKS5 与 HTTP 共用这一个 <code>127.0.0.1</code> 端口（默认 10808）。如果旧 WSL 客户端仍占用 1080，请先停止它或改用其他端口。</p></div>
                  <div class="setting-control"><input class="input" type="number" name="localPort" min="1024" max="65535" value="${esc(st.localPort)}"${inputDisabled}${lockTitle}></div>
                </div>
                <div class="switch-list" style="margin:0 0 15px">
                  ${switchRow('allowLan', '允许局域网访问', '让同一局域网的其他设备使用本地入口（也会改变防火墙提示）', st.allowLan, switchDisabled)}
                  ${switchRow('autoSystemProxy', '连接时自动启用系统代理', '把 Windows 系统代理指向本机入口，断开时恢复', st.autoSystemProxy, false)}
                </div>
                <div class="callout info">${icon('info')}<div>浏览器和应用读取 Windows 系统代理后会自动走这里。Firefox 可在网络设置中选择“使用系统代理”，或手动填写 HTTP 代理 <code>127.0.0.1:${esc(st.localPort)}</code>。</div></div>
                <p class="setting-hint">系统代理修改的是当前 Windows 用户的 WinINET 设置，并在断开或退出应用时恢复；如果被其他程序改过则不会覆盖它。</p>
              </section>

              <section class="card settings-card">
                <h3 class="settings-heading"><span class="settings-heading-icon">${icon('shield')}</span>TUN 全流量模式</h3>
                ${!s.tunAvailable ? `<div class="callout danger settings-callout">${icon('alert')}<div><strong>缺少 wintun.dll</strong><br>请确认安装目录中存在 wintun.dll，再启用 TUN 模式。</div></div>` : ''}
                ${s.tunAvailable && !s.runningAsAdmin ? `<div class="callout warn settings-callout">${icon('lock')}<div><strong>当前不是管理员</strong><br>TUN 会创建 Wintun 虚拟网卡并修改系统路由，需要以管理员身份运行。重启不会丢失配置。<div class="callout-actions"><button class="btn btn-sm" type="button" data-action="relaunch-admin">${icon('shield')}以管理员身份重启</button></div></div></div>` : ''}
                <div class="switch-list" style="margin:0 0 13px">
                  ${switchRow('tunMode', '启用 TUN 模式', '通过 Wintun 虚拟网卡接管 IPv4 系统流量', st.tunMode, switchDisabled)}
                  ${switchRow('autoMtu', '自动探测 MTU', '探测端到端可用 MTU，并取它与上限的较小值', st.autoMtu, switchDisabled)}
                </div>
                <div class="setting-row">
                  <div class="setting-copy"><h4>IPv6 策略</h4><p><code>dual</code> 尝试经隧道承载 IPv6，出口不支持时用防火墙阻断泄漏；<code>block</code> 始终阻断；<code>off</code> 不处理主机 IPv6。</p></div>
                  <div class="setting-control setting-control-wide"><select class="input" name="tunIpv6"${inputDisabled}${lockTitle}>
                    <option value="dual"${st.tunIpv6 === 'dual' ? ' selected' : ''}>dual · 双栈优先</option>
                    <option value="block"${st.tunIpv6 === 'block' ? ' selected' : ''}>block · 阻断 IPv6</option>
                    <option value="off"${st.tunIpv6 === 'off' ? ' selected' : ''}>off · 不处理</option>
                  </select></div>
                </div>
                <div class="setting-row">
                  <div class="setting-copy"><h4>TUN MTU 上限</h4><p>Wintun 接口的 MTU。默认 1280，适合大多数抗审查隧道。</p></div>
                  <div class="setting-control"><input class="input" type="number" name="tunMtu" min="1280" max="9000" value="${esc(st.tunMtu)}"${inputDisabled}${lockTitle}></div>
                </div>
                <div class="callout" style="margin-bottom:13px">${icon('info')}<div>TUN 模式会把 <code>0.0.0.0/0</code> 路由到 Wintun 虚拟网卡；服务器地址会被固定到物理网卡的绕行路由，避免回环。退出或断开时会自动清理。</div></div>
              </section>

            </div>
            <div class="settings-column">
              <section class="card settings-card">
                <h3 class="settings-heading"><span class="settings-heading-icon">${icon('settings')}</span>启动与外观</h3>
                <div class="switch-list" style="margin:0 0 12px">
                  ${switchRow('autoConnect', '启动后自动连接', '应用启动并加载配置后自动连接当前选中的配置', st.autoConnect, false)}
                  ${switchRow('launchAtLogin', '开机自动启动', '登录 Windows 后在当前用户下启动 TiredVPN', st.launchAtLogin, false)}
                  ${switchRow('closeToTray', '关闭时保留在托盘', '关闭窗口时最小化到系统托盘，代理仍继续运行', st.closeToTray, false)}
                </div>
                <div class="setting-row">
                  <div class="setting-copy"><h4>主题</h4><p>默认深色。选择“跟随系统”时，会随 Windows 的明暗模式切换。</p></div>
                  <div class="setting-control setting-control-wide"><select class="input" name="theme">
                    <option value="dark"${st.theme === 'dark' ? ' selected' : ''}>深色</option>
                    <option value="light"${st.theme === 'light' ? ' selected' : ''}>浅色</option>
                    <option value="system"${st.theme === 'system' ? ' selected' : ''}>跟随系统</option>
                  </select></div>
                </div>
                <p class="setting-hint">快捷键：主题按钮可快速在深色/浅色间切换并保存。</p>
              </section>

              <section class="card settings-card">
                <h3 class="settings-heading"><span class="settings-heading-icon">${icon('command')}</span>高级与数据</h3>
                <div class="switch-list" style="margin:0 0 12px">
                  ${switchRow('debugLogs', '调试日志', '输出更详细的握手与策略日志（连接中可以切换）', st.debugLogs, false)}
                </div>
                <div class="setting-row">
                  <div class="setting-copy"><h4>重新探测间隔</h4><p>会话中重新评估策略的频率，默认 5 分钟。设置得更短会增加探测流量。</p></div>
                  <div class="setting-control"><input class="input" type="number" name="reprobeMinutes" min="1" max="1440" value="${esc(st.reprobeMinutes)}"${inputDisabled}${lockTitle}></div>
                </div>
                <div class="setting-row">
                  <div class="setting-copy"><h4>数据与日志目录</h4><p id="settings-data-dir" class="mono" style="font-size:10.5px;overflow-wrap:anywhere">${esc(s.dataDir || '—')}</p></div>
                  <div class="setting-control" style="gap:5px"><button class="icon-button-sm" type="button" data-copy-target="settings-data-dir" title="复制数据目录" aria-label="复制数据目录">${icon('copy')}</button><button class="btn btn-sm" type="button" data-action="open-data-dir">${icon('folder')}打开</button></div>
                </div>
                <div class="callout" style="margin-bottom:13px">${icon('lock')}<div>共享密钥由 Windows DPAPI 加密保存，只有当前 Windows 用户能够解密。连接日志和配置都留在本机，不会上传。</div></div>
              </section>

              <section class="card settings-card">
                <div class="about-brand"><span class="brand-mark">${BRAND_MARK}</span><div><strong>TiredVPN for Windows</strong><span>原生 Windows 客户端 · 基于 TiredVPN 核心</span></div></div>
                <p class="about-copy">沿用 TiredVPN 的协议、21 种自适应策略与代理/TUN 中继逻辑，不再需要 WSL 或 Linux 二进制。界面参考 FlClash 的仪表盘、圆角卡片与侧栏布局，但为单隧道模型重新设计。</p>
                <div class="about-links">
                  <button class="btn btn-sm" type="button" data-external="https://github.com/tiredvpn/tiredvpn">${icon('external')}TiredVPN 仓库</button>
                  <button class="btn btn-sm" type="button" data-external="https://github.com/concord-net/FlClash">${icon('external')}FlClash 参考</button>
                  <button class="btn btn-sm" type="button" data-external="https://github.com/tiredvpn/tiredvpn/blob/main/LICENSE">${icon('external')}AGPL-3.0 许可</button>
                </div>
                <div class="about-meta"><span>核心 ${esc(s.coreVersion || '1.11.9')}</span><span>桌面外壳 1.11.10</span><span>目标 Windows 10/11 x64</span></div>
              </section>
            </div>
          </div>
        </form>
      </div>`;
  }

  function renderSettingsPage(s) {
    const page = document.getElementById('page');
    if (!page || !s) return;
    const prevScroll = page.scrollTop;
    page.innerHTML = settingsFormShell(s);
    state.settingsSig = JSON.stringify([s.settings, s.running, s.runningAsAdmin, s.tunAvailable]);
    state.settingsDirty = false;
    page.scrollTop = prevScroll;
  }

  function updateSettingsPage(s, opts) {
    if (!s) return;
    const form = document.getElementById('settings-form');
    if (!form) return;
    const signature = JSON.stringify([s.settings, s.running, s.runningAsAdmin, s.tunAvailable]);
    if (!state.settingsDirty && signature !== state.settingsSig) {
      renderSettingsPage(s);
    }
  }

  function markSettingsDirty() {
    if (state.route !== 'settings') return;
    state.settingsDirty = true;
    const btn = document.getElementById('settings-save');
    if (btn) btn.disabled = false;
    const note = document.querySelector('.settings-bar-note span');
    if (note) note.textContent = '有未保存的更改。点击“保存设置”使其生效。';
  }

  function settingValue(form, name, fallback) {
    const el = form.elements[name];
    if (!el || el.disabled) return fallback;
    if (el.type === 'hidden' && (el.value === 'true' || el.value === 'false')) return el.value === 'true';
    return el.value;
  }

  function readSettingsForm(form, s) {
    const old = s.settings;
    const num = (name) => {
      const v = settingValue(form, name, old[name]);
      return Number(v);
    };
    return {
      localPort: num('localPort'),
      allowLan: Boolean(settingValue(form, 'allowLan', old.allowLan)),
      autoSystemProxy: Boolean(settingValue(form, 'autoSystemProxy', old.autoSystemProxy)),
      tunMode: Boolean(settingValue(form, 'tunMode', old.tunMode)),
      autoConnect: Boolean(settingValue(form, 'autoConnect', old.autoConnect)),
      launchAtLogin: Boolean(settingValue(form, 'launchAtLogin', old.launchAtLogin)),
      closeToTray: Boolean(settingValue(form, 'closeToTray', old.closeToTray)),
      theme: String(settingValue(form, 'theme', old.theme)),
      debugLogs: Boolean(settingValue(form, 'debugLogs', old.debugLogs)),
      tunIpv6: String(settingValue(form, 'tunIpv6', old.tunIpv6)),
      tunMtu: num('tunMtu'),
      autoMtu: Boolean(settingValue(form, 'autoMtu', old.autoMtu)),
      reprobeMinutes: num('reprobeMinutes'),
    };
  }

  async function submitSettingsForm(form) {
    const s = state.current;
    if (!s) return;
    const next = readSettingsForm(form, s);
    if (!Number.isFinite(next.localPort) || next.localPort < 1024 || next.localPort > 65535) {
      toast('本地端口必须在 1024–65535 之间', 'error');
      return;
    }
    if (!Number.isFinite(next.tunMtu) || next.tunMtu < 1280 || next.tunMtu > 9000) {
      toast('TUN MTU 必须在 1280–9000 之间', 'error');
      return;
    }
    if (!Number.isFinite(next.reprobeMinutes) || next.reprobeMinutes < 1 || next.reprobeMinutes > 1440) {
      toast('重新探测间隔必须在 1–1440 分钟之间', 'error');
      return;
    }
    if (next.tunMode && !s.settings.tunMode && !s.running) {
      if (!s.tunAvailable) {
        toast('缺少 wintun.dll，无法启用 TUN 模式', 'error');
        return;
      }
      if (!s.runningAsAdmin) {
        toast('当前不是管理员，无法启用 TUN 模式。请先点击“以管理员身份重启”。', 'error');
        return;
      }
    }
    const btn = document.getElementById('settings-save');
    if (btn) btn.disabled = true;
    try {
      const saved = await api.UpdateSettings(next);
      state.current.settings = saved.settings || saved;
      state.settingsDirty = false;
      state.settingsSig = '';
      toast('设置已保存', 'success');
      await refreshState(true);
      updateCurrentPage(state.current, { force: true });
    } catch (err) {
      toast(errorText(err), 'error');
      if (btn) btn.disabled = false;
    }
  }

  function resetSettings() {
    const s = state.current;
    if (!s) return;
    state.settingsDirty = false;
    state.savedTheme = '';
    applyTheme(s.settings.theme);
    renderSettingsPage(s);
  }

  // -----------------------------------------------------------------------
  // Modal machinery
  // -----------------------------------------------------------------------

  function openModal(html) {
    const root = document.getElementById('modal-root');
    root.innerHTML = html;
    state.modal = true;
    const backdrop = root.querySelector('.modal-backdrop');
    if (backdrop) {
      backdrop.addEventListener('mousedown', (event) => {
        if (event.target === backdrop) closeModal();
      });
    }
    const focusable = root.querySelector('input:not([type="hidden"]):not([disabled]), textarea, select, #confirm-action');
    if (focusable) setTimeout(() => { try { focusable.focus({ preventScroll: true }); } catch (_) { /* noop */ } }, 60);
  }

  function closeModal() {
    const root = document.getElementById('modal-root');
    if (!root || !root.innerHTML) {
      state.modal = false;
      return;
    }
    root.innerHTML = '';
    state.modal = false;
    if (state.current) {
      updateChrome(state.current);
      updateCurrentPage(state.current, { force: true });
    }
  }

  function openConfirm(config) {
    openModal(`
      <div class="modal-backdrop">
        <div class="modal modal-small" role="dialog" aria-modal="true" aria-labelledby="confirm-title">
          <div class="modal-head">
            <div><h3 class="modal-title" id="confirm-title">${esc(config.title)}</h3></div>
            <button class="icon-button" type="button" data-action="modal-close" aria-label="关闭">${icon('x')}</button>
          </div>
          <div class="modal-body"><p class="modal-desc" style="margin:0;color:var(--text-2);font-size:12.5px;line-height:1.75">${esc(config.desc)}</p></div>
          <div class="modal-foot">
            <button class="btn" type="button" data-action="modal-close">取消</button>
            <button class="btn ${config.danger ? 'btn-danger' : 'btn-primary'}" id="confirm-action" type="button">${esc(config.confirmLabel || '确认')}</button>
          </div>
        </div>
      </div>`);
    const btn = document.getElementById('confirm-action');
    btn.addEventListener('click', async () => {
      if (btn.disabled) return;
      btn.disabled = true;
      try {
        await config.onConfirm();
      } catch (err) {
        toast(errorText(err), 'error');
        btn.disabled = false;
      }
    });
    setTimeout(() => btn.focus(), 60);
  }

  function openAdminModal() {
    openModal(`
      <div class="modal-backdrop">
        <div class="modal modal-small" role="dialog" aria-modal="true" aria-labelledby="admin-title">
          <div class="modal-head">
            <div><h3 class="modal-title" id="admin-title">TUN 模式需要管理员权限</h3><p class="modal-desc">TUN 会创建 Wintun 虚拟网卡并修改系统路由，因此普通权限无法启用。</p></div>
            <button class="icon-button" type="button" data-action="modal-close" aria-label="关闭">${icon('x')}</button>
          </div>
          <div class="modal-body">
            <div class="callout warn">${icon('shield')}<div>点击下面的按钮后 Windows 会弹出 UAC 确认框。应用会断开当前连接并重新启动；配置与日志不会丢失。</div></div>
          </div>
          <div class="modal-foot">
            <button class="btn" type="button" data-action="modal-close">暂不</button>
            <button class="btn btn-primary" id="admin-relaunch" type="button">${icon('shield')}以管理员身份重启</button>
          </div>
        </div>
      </div>`);
    const btn = document.getElementById('admin-relaunch');
    btn.addEventListener('click', async () => {
      if (btn.disabled) return;
      btn.disabled = true;
      await relaunchAdmin();
      if (btn.isConnected) btn.disabled = false;
    });
  }

  // -----------------------------------------------------------------------
  // Actions
  // -----------------------------------------------------------------------

  async function copyToClipboard(text) {
    if (!text) throw new Error('没有可复制的内容');
    if (api && typeof api.CopyText === 'function') {
      await api.CopyText(text);
      return;
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(text);
      return;
    }
    throw new Error('当前环境不支持复制');
  }

  async function copyFromTarget(id) {
    const el = document.getElementById(id);
    const text = el ? String(el.textContent || '').trim() : '';
    if (!text || text === '—' || text === '正在探测…') {
      toast('暂无可复制的内容', 'info');
      return;
    }
    try {
      await copyToClipboard(text);
      toast('已复制到剪贴板', 'success');
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  async function pushHistory(s) {
    const now = Date.now();
    if (now - state.lastHistoryAt < 650) return;
    state.lastHistoryAt = now;
    state.history.up.push(Math.max(0, Number(s.uploadRate) || 0));
    state.history.down.push(Math.max(0, Number(s.downloadRate) || 0));
    if (state.history.up.length > H) state.history.up.splice(0, state.history.up.length - H);
    if (state.history.down.length > H) state.history.down.splice(0, state.history.down.length - H);
  }

  let refreshing = false;
  async function refreshState(forceLogs) {
    if (refreshing || !api) return;
    refreshing = true;
    state.refreshing = true;
    try {
      const s = await api.GetState();
      if (!s) return;
      state.current = s;
      state.pollError = '';
      if (s.logCount !== state.logsSeq) {
        try {
          const logs = await api.GetLogs();
          state.logs = Array.isArray(logs) ? logs : [];
          state.logsSeq = s.logCount;
        } catch (_) { /* the log endpoint is diagnostics only; state still refreshes */ }
      }
      await pushHistory(s);
      updateChrome(s);
      if (!state.modal) updateCurrentPage(s, {});
      else if (state.route === 'dashboard') {
        // Keep the background live even when a dialog is open, but never
        // re-render form contents the user may be editing.
        updateChrome(s);
      }
    } catch (err) {
      if (!state.pollError) {
        state.pollError = errorText(err);
        console.error('state refresh failed', err);
      }
    } finally {
      refreshing = false;
      state.refreshing = false;
    }
  }

  let connectingLocal = false;
  async function toggleConnection() {
    const s = state.current;
    if (!s || connectingLocal) return;
    if (s.status === 'stopping') return;
    connectingLocal = true;
    try {
      if (s.running) {
        await api.Stop();
        toast('已断开连接', 'success');
      } else if (!s.profiles || !s.profiles.length) {
        navigate('profiles');
        openProfileModal();
        return;
      } else {
        const p = selectedProfile(s);
        await api.Start((p && p.id) || s.selectedProfileId || '');
        toast(s.settings.tunMode ? '正在建立 TUN 全流量隧道…' : '正在连接 TiredVPN…', 'info');
      }
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
      await refreshState(true);
    } finally {
      connectingLocal = false;
    }
  }

  async function toggleSystemProxy() {
    const s = state.current;
    if (!s) return;
    const next = !s.settings.autoSystemProxy;
    try {
      await api.SetSystemProxyEnabled(next);
      toast(next ? '已启用系统代理（连接后生效）' : '已关闭系统代理', 'success');
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  async function toggleTun() {
    const s = state.current;
    if (!s) return;
    if (s.running) {
      toast('请先断开连接，再切换 TUN 模式', 'info');
      return;
    }
    const enable = !s.settings.tunMode;
    if (enable) {
      if (!s.tunAvailable) {
        toast('缺少 wintun.dll，无法启用 TUN 模式', 'error');
        return;
      }
      if (!s.runningAsAdmin) {
        openAdminModal();
        return;
      }
    }
    try {
      await api.SetTunMode(enable);
      toast(enable ? '已启用 TUN 模式，将在下次连接时生效' : '已关闭 TUN 模式', 'success');
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  async function relaunchAdmin() {
    try {
      await api.RelaunchAsAdmin();
      closeModal();
      if (isDemo) {
        await refreshState(true);
        toast('演示：已模拟以管理员身份重启', 'success');
      } else {
        toast('正在以管理员身份重新启动…', 'info');
      }
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  async function refreshExit() {
    try {
      const ip = await api.RefreshExitIP();
      toast('出口 IP 已刷新：' + ip, 'success');
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  async function toggleThemeFromTopbar() {
    const s = state.current;
    if (!s) return;
    const current = resolvedTheme(s.settings.theme);
    const next = current === 'dark' ? 'light' : 'dark';
    if (state.route === 'settings' && state.settingsDirty) {
      const select = document.querySelector('#settings-form [name="theme"]');
      if (select) {
        select.value = next;
        applyTheme(next);
        markSettingsDirty();
      }
      return;
    }
    try {
      const saved = await api.UpdateSettings({ ...s.settings, theme: next });
      state.current.settings = (saved && saved.settings) || saved || { ...s.settings, theme: next };
      state.savedTheme = '';
      await refreshState(true);
    } catch (err) {
      toast(errorText(err), 'error');
    }
  }

  function handleExternal(url) {
    if (!url) return;
    if (api && typeof api.OpenExternal === 'function') {
      api.OpenExternal(url).catch((err) => toast(errorText(err), 'error'));
    } else {
      window.open(url, '_blank', 'noopener,noreferrer');
    }
  }

  function bindStaticListeners() {
    const quick = document.getElementById('quick-connect');
    if (quick) quick.addEventListener('click', toggleConnection);
    const side = document.getElementById('side-status');
    if (side) side.addEventListener('click', () => navigate('dashboard'));
    const theme = document.getElementById('theme-toggle');
    if (theme) theme.addEventListener('click', toggleThemeFromTopbar);
    const collapse = document.getElementById('sidebar-collapse');
    if (collapse) collapse.addEventListener('click', () => toggleSidebar());

    document.addEventListener('click', async (event) => {
      const external = event.target.closest('[data-external]');
      if (external) {
        event.preventDefault();
        handleExternal(external.dataset.external);
        return;
      }
      const copyBtn = event.target.closest('[data-copy-target]');
      if (copyBtn) {
        event.preventDefault();
        copyFromTarget(copyBtn.dataset.copyTarget);
        return;
      }
      const sw = event.target.closest('[data-switch]');
      if (sw && !sw.dataset.action && !sw.disabled) {
        event.preventDefault();
        const next = sw.getAttribute('aria-checked') !== 'true';
        sw.setAttribute('aria-checked', String(next));
        if (sw.dataset.formControl === '1') {
          const form = sw.closest('form');
          const hidden = form ? form.querySelector('input[type="hidden"][name="' + sw.dataset.switch + '"]') : null;
          if (hidden) hidden.value = next ? 'true' : 'false';
          if (form && form.id === 'settings-form') markSettingsDirty();
        } else if (sw.dataset.switch === 'logAuto') {
          state.logsAuto = next;
          if (next) {
            const scroller = document.getElementById('logs-scroll');
            if (scroller) scroller.scrollTop = scroller.scrollHeight;
          }
        }
        return;
      }
      const act = event.target.closest('[data-action]');
      if (act) {
        event.preventDefault();
        await handleAction(act, event);
        return;
      }
      const routeEl = event.target.closest('[data-route]');
      if (routeEl) {
        event.preventDefault();
        navigate(routeEl.dataset.route);
      }
    });

    document.addEventListener('submit', async (event) => {
      const form = event.target;
      if (!form || !form.id) return;
      if (!['profile-form', 'import-form', 'settings-form'].includes(form.id)) return;
      event.preventDefault();
      if (form.id === 'profile-form') await submitProfileForm(form);
      else if (form.id === 'import-form') await submitImportForm(form);
      else if (form.id === 'settings-form') await submitSettingsForm(form);
    });

    document.addEventListener('input', (event) => {
      const t = event.target;
      if (t.id === 'log-search') {
        state.logQuery = t.value;
        updateLogsPage(state.current, { force: true });
        return;
      }
      if (t.closest && t.closest('#settings-form')) {
        markSettingsDirty();
        if (t.name === 'theme') applyTheme(t.value);
      }
    });

    document.addEventListener('change', (event) => {
      const t = event.target;
      if (t.id === 'log-level') {
        state.logLevel = t.value;
        updateLogsPage(state.current, { force: true });
        return;
      }
      if (t.closest && t.closest('#settings-form')) {
        markSettingsDirty();
        if (t.name === 'theme') applyTheme(t.value);
      }
    });

    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && state.modal) {
        event.preventDefault();
        closeModal();
      }
    });
  }

  async function handleAction(el, event) {
    const action = el.dataset.action;
    if (!action) return;
    const id = el.dataset.id || '';
    switch (action) {
      case 'toggle-connection':
        await toggleConnection();
        break;
      case 'open-profile-modal':
        openProfileModal(id || null);
        break;
      case 'open-import-modal':
        openImportModal();
        break;
      case 'modal-close':
        closeModal();
        break;
      case 'select-profile':
        await selectProfile(id);
        break;
      case 'delete-profile':
        askDeleteProfile(id);
        break;
      case 'copy-url':
        await copyConnectionUrl(id);
        break;
      case 'toggle-system-proxy':
        await toggleSystemProxy();
        break;
      case 'toggle-tun':
        await toggleTun();
        break;
      case 'toggle-secret': {
        const input = document.getElementById('profile-secret');
        if (input) {
          const show = input.type === 'password';
          input.type = show ? 'text' : 'password';
          el.innerHTML = icon(show ? 'eye-off' : 'eye');
        }
        break;
      }
      case 'export-logs':
        await exportLogs();
        break;
      case 'clear-logs':
        askClearLogs();
        break;
      case 'refresh-exit':
        await refreshExit();
        break;
      case 'relaunch-admin':
        await relaunchAdmin();
        break;
      case 'reset-settings':
        resetSettings();
        break;
      case 'save-settings': {
        const settingsForm = document.getElementById('settings-form');
        if (settingsForm) await submitSettingsForm(settingsForm);
        break;
      }
      case 'submit-profile-form': {
        const profileForm = document.getElementById('profile-form');
        if (profileForm) await submitProfileForm(profileForm);
        break;
      }
      case 'submit-import-form': {
        const importForm = document.getElementById('import-form');
        if (importForm) await submitImportForm(importForm);
        break;
      }
      case 'open-data-dir':
        try {
          await api.OpenDataDir();
        } catch (err) {
          toast(errorText(err), 'error');
        }
        break;
      default:
        break;
    }
  }

  // -----------------------------------------------------------------------
  // Routing and page updates
  // -----------------------------------------------------------------------

  function renderShellFor(route) {
    switch (route) {
      case 'profiles': return renderProfilesShell();
      case 'proxies': return renderProxiesShell();
      case 'connections': return renderConnectionsShell();
      case 'logs': return renderLogsShell();
      case 'settings': return settingsFormShell(state.current);
      default: return renderDashboardShell();
    }
  }

  function navigate(route, opts) {
    if (!PAGES[route]) return;
    const first = !opts || !opts.initial;
    if (state.route === route && !(opts && opts.force)) return;
    if (state.modal) closeModal();
    state.route = route;
    try { localStorage.setItem('tiredvpn.route', route); } catch (_) { /* noop */ }
    document.body.dataset.route = route;
    if (state.current) applyTheme(state.current.settings.theme);
    const page = document.getElementById('page');
    page.className = 'page' + (route === 'logs' ? ' logs-mode' : '');
    page.innerHTML = renderShellFor(route);
    page.scrollTop = 0;
    state.sig = {};
    state.logsKey = '';
    state.settingsDirty = false;
    if (route === 'settings' && state.current) {
      state.settingsSig = JSON.stringify([state.current.settings, state.current.running, state.current.runningAsAdmin, state.current.tunAvailable]);
    }
    if (route === 'logs' && state.current) state.seenLogCount = state.current.logCount || 0;
    if (state.current) {
      updateChrome(state.current);
      updateCurrentPage(state.current, { force: true, routeChanged: true });
    }
    if (route === 'logs') refreshLogs(true);
    if (first && state.current) {
      const inner = page.querySelector('.page-inner');
      if (inner) inner.classList.add('enter');
    }
  }

  function currentPageShellForTests() {
    return { route: state.route, pages: Object.keys(PAGES), isDemo };
  }

  function updateCurrentPage(s, opts) {
    if (!s) return;
    switch (state.route) {
      case 'dashboard': updateDashboard(s, opts); break;
      case 'profiles': updateProfiles(s, opts); break;
      case 'proxies': updateProxies(s, opts); break;
      case 'connections': updateConnections(s, opts); break;
      case 'logs': updateLogsPage(s, opts); break;
      case 'settings': updateSettingsPage(s, opts); break;
      default: break;
    }
  }

  // -----------------------------------------------------------------------
  // Boot
  // -----------------------------------------------------------------------

  function fatal(message) {
    document.body.classList.remove('booting');
    const page = document.getElementById('page');
    if (page) {
      page.innerHTML = `<div class="page-inner enter"><div class="empty-state"><div class="empty-art">${icon('alert')}</div><h3>无法打开界面</h3><p>${esc(message)}</p><p>请从 TiredVPN.exe 启动，或重新安装应用。</p></div></div>`;
    }
  }

  async function boot() {
    if (!api) {
      fatal('没有检测到 TiredVPN 桌面桥接（window.go.main.App）。');
      return;
    }
    try {
      state.current = await api.GetState();
    } catch (err) {
      fatal('读取应用状态失败：' + errorText(err));
      return;
    }
    try {
      state.logs = (await api.GetLogs()) || [];
      state.logsSeq = state.current.logCount;
    } catch (_) {
      state.logs = [];
    }
    state.seenLogCount = state.current.logCount || 0;
    state.savedTheme = state.current.settings.theme;
    applyTheme(state.current.settings.theme);
    if (isDemo) {
      for (let i = 0; i < state.history.up.length; i += 1) {
        state.history.up[i] = Math.max(0, Math.round(170 * 1024 * (0.74 + 0.22 * Math.sin(i / 2.7) + 0.08 * Math.sin(i / 1.1))));
        state.history.down[i] = Math.max(0, Math.round(2.25 * 1024 * 1024 * (0.76 + 0.24 * Math.sin(i / 3.3 + 0.9) + 0.06 * Math.sin(i / 1.3))));
      }
    }
    try {
      if (new URLSearchParams(window.location.search).has('debug')) {
        document.title = 'TiredVPN · ' + window.innerWidth + '×' + window.innerHeight + ' @' + window.devicePixelRatio;
      }
    } catch (_) { /* noop */ }

    try {
      const collapsed = localStorage.getItem('tiredvpn.sidebar');
      if (collapsed === '1' || (collapsed === null && window.innerWidth < 1120)) toggleSidebar(true);
    } catch (_) { /* noop */ }

    bindStaticListeners();
    let initialRoute = 'dashboard';
    try {
      const savedRoute = localStorage.getItem('tiredvpn.route');
      if (savedRoute && PAGES[savedRoute]) initialRoute = savedRoute;
    } catch (_) { /* noop */ }
    state.route = initialRoute;
    document.body.dataset.route = initialRoute;
    document.getElementById('page').className = 'page' + (initialRoute === 'logs' ? ' logs-mode' : '');
    document.getElementById('page').innerHTML = renderShellFor(initialRoute);
    state.settingsSig = initialRoute === 'settings' ? JSON.stringify([state.current.settings, state.current.running, state.current.runningAsAdmin, state.current.tunAvailable]) : '';
    state.sig = {};
    if (initialRoute === 'logs') state.seenLogCount = state.current.logCount || 0;
    document.body.classList.remove('booting');
    updateChrome(state.current);
    updateCurrentPage(state.current, { force: true, routeChanged: true });
    if (initialRoute === 'logs') refreshLogs(true);
    setInterval(refreshState, 800);

    window.addEventListener('resize', () => {
      if (state.route === 'connections') drawTrafficChart();
    });
    if (window.matchMedia) {
      const mq = window.matchMedia('(prefers-color-scheme: dark)');
      const onSystemTheme = () => {
        if (state.current && state.current.settings.theme === 'system' && !(state.route === 'settings' && state.settingsDirty)) {
          applyTheme('system');
        }
      };
      if (mq.addEventListener) mq.addEventListener('change', onSystemTheme);
    }
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      try {
        window.runtime.EventsOn('tiredvpn:toast', (message) => toast(String(message), 'error'));
      } catch (_) { /* event bridge is optional */ }
    }
  }

  window.__TiredVPNUI = { version: '1.11.10', isDemo, currentPageShellForTests };

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot);
  else boot();
})();
