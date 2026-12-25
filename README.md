# TiredVPN for Windows

> 原生 Windows 客户端：直接复用 [TiredVPN](https://github.com/tiredvpn/tiredvpn) v1.11.9 的 Go 核心逻辑，不再需要 WSL、Linux 二进制或转发的本地端口。界面参考 [FlClash](https://github.com/concord-net/FlClash) 的侧栏、圆角卡片和仪表盘布局。

当前 Windows 外壳版本：**1.11.10**（核心仍为 TiredVPN 1.11.9）。

![TiredVPN for Windows 仪表盘（深色）](docs/screenshots/dashboard-dark.png)

这是一个独立维护的 Windows 桌面外壳 + Windows 平台适配，不是 TiredVPN 官方发行版。上游在 v1.11.9 明确写着“Windows is not supported”；本项目解决了阻止 Windows 构建和运行的具体问题，并保留上游 AGPL-3.0 许可和完整源码。

## 下载

源码在本仓库维护，可直接运行的构建产物在 **[GitHub Releases](https://github.com/GoodFish-Useless/tiredvpn-windows/releases/latest)**：

- `TiredVPN-1.11.10-setup.exe` — Windows 安装包
- `TiredVPN-1.11.10-portable.zip` — 免安装便携包
- `SHA256SUMS.txt` — 校验和

### v1.11.10 修复

- **TUN 再次连接报 `set IPv4 address: The object already exists`**：Windows 会把 Wintun 适配器友好名改为 `TiredVPN 1`，而旧代码下次仍用 `TiredVPN` 请求复用，结果 Wintun 新建了另一个适配器，旧适配器上的 `10.8.0.2` 和新适配器冲突。现在先查找实际友好名并复用同一适配器，同时清理其他遗留 TiredVPN 适配器的旧地址与路由；遇到 Windows 重复地址错误时还会按 WireGuard for Windows 的方式清理后重试。
- **IPv6 泄漏阻断规则从未生效**：原命令的 `remoteip=::/0` 被 `netsh advfirewall` 判为无效前缀。现改为覆盖全部 IPv6 的 `remoteip=::/1,8000::/1`。
- **“界面演示”徽标常显**：`.demo-badge` 的 `display:inline-flex` 覆盖了 HTML `hidden` 属性。已添加全局 `[hidden]{display:none!important}` 并在脚本中同步设置 `style.display`，普通启动不再显示徽标或加载演示数据。

## 特性

- **真正的 Windows 客户端**：一个 `TiredVPN.exe` + `wintun.dll`，直接启动隧道；不需要打开终端或 WSL。
- **复用 TiredVPN 核心**：直接 import 上游 `internal/client`、`internal/strategy`、`internal/tun` 等包，协议、REALITY、uTLS、21 种自适应策略、连接池、QUIC 选项与会话内回退均来自上游代码，不是重写的简化版。
- **FlClash 风格界面**：仪表盘、配置卡片、策略页、连接流量图、日志、设置；支持深色/浅色/跟随系统。
- **系统代理**：连接时设置当前用户的 WinINET 代理，断开/退出时还原；修改前会保存快照，退出时可从崩溃中恢复。若代理被别的程序改过，不会强行覆盖。
- **TUN 全流量模式（需管理员）**：通过 Wintun 虚拟网卡接入系统的 IP Helper 路由/地址 API；带服务器绕行路由、指定路由、IPv6 双栈/阻断策略及清理。非管理员可通过界面上的“以管理员身份重启”进行 UAC 提权。
- **密钥保护**：共享密钥使用 Windows DPAPI 以当前用户身份加密后写入 `config.json`，不会回显或发送给 WebView。
- **导入连接链接**：支持 `tired://` / `tiredvpn://` 链接（`secret`、`strategy`、`cover`、`sni`、`quic`、`fallback`、`rtt` 等参数）。
- **托盘与开机启动**：关闭到托盘、托盘里连接/断开、显示主窗口、退出；开机启动写入当前用户 `Run` 项。
- **可观测性**：核心日志（含磁盘日志）、实时上传/下载速率、出口 IP 探测、策略成功/失败/延迟/置信度指标。
- **安全退出**：修复了上游代理模式在收到信号后调用 `os.Exit(0)` 的问题，嵌入到桌面进程后可优雅停止并释放监听端口。

![浅色主题](docs/screenshots/dashboard-light.png)

## 快速开始

### 直接运行

1. 从 [Releases](https://github.com/GoodFish-Useless/tiredvpn-windows/releases/latest) 下载并解压 `TiredVPN-1.11.10-portable.zip`，或运行 `TiredVPN-1.11.10-setup.exe`。
2. 保持 `TiredVPN.exe` 与 `wintun.dll` 在同一目录——TUN 模式会加载它，仅用本地代理时不需要。
3. 启动 `TiredVPN.exe`。Windows 10/11 通常自带 WebView2 Runtime；若提示缺失，请安装 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。
4. 在“配置”页：
   - 粘贴 TiredVPN 生成的 `tired://...` 链接并导入，或
   - 手动填写服务器 `host:port`、共享密钥、伪装域名与 REALITY SNI。
5. 回到“仪表盘”，点击中央按钮连接。系统会自动探测/选择策略并显示出口 IP。

> 旧 WSL 客户端和新客户端可以共存：新客户端默认使用本地端口 **10808**，旧配置则常用 1080/8118。若 10808 被占用，在设置中换一个 1024–65535 的端口即可。

### 从旧 WSL 配置迁移

旧 WSL 的 `tiredvpn` 启动参数可直接对应到“新建配置”表单：

| WSL 启动参数 | 界面字段 |
|---|---|
| `-server 203.0.113.10:443` | 服务器地址 |
| `-secret ...` | 共享密钥 |
| `-strategy reality` | 策略（`auto` 为自动选择） |
| `-cover www.cloudflare.com` | 伪装域名（cover） |
| `-reality-sni www.cloudflare.com` | REALITY SNI 列表 |
| `-fallback=false` | 关闭“自动回退” |
| `-quic` / `-rtt-masking` | “启用 QUIC” / “RTT 混淆” |

如果旧环境里保存了连接链接（如 `tired://host:port?secret=...&sni=...`），直接用“导入连接链接”更快。**链接里包含共享密钥，不要发给不可信的人。**

### 系统代理与 TUN 的区别

- **系统代理**（默认不启用）：只影响读取 Windows 系统代理的应用（大多数浏览器/桌面应用）；Firefox 可在网络设置中选择“使用系统代理”，或手动填写 `http://127.0.0.1:10808`。本地入口同时支持 SOCKS5 和 HTTP 自动识别。无论系统代理开关是否打开，`127.0.0.1:10808` 的 SOCKS5/HTTP 入口在连接后都可用。
- **TUN 模式**：创建 Wintun 虚拟网卡并把 `0.0.0.0/0` 路由进去，接管系统 IPv4 流量。需要管理员权限；请在断开状态切换，下次连接生效。IPv6 策略：
  - `dual`（默认）：向服务端请求双栈；若出口没有 IPv6 能力，则通过 Windows 防火墙规则阻断外发 IPv6，避免泄漏。
  - `block`：不请求双栈，始终阻断 IPv6。
  - `off`：不处理主机 IPv6（仅当你自行保证不会泄漏时使用）。

TUN 模式下还会同时保留本地 SOCKS5/HTTP 入口，方便脚本或其他程序直接指定。

## 界面一览

| 配置 | 策略 |
|---|---|
| ![配置](docs/screenshots/profiles.png) | ![策略](docs/screenshots/strategies.png) |
| **连接 / 流量** | **日志** |
| ![连接](docs/screenshots/connections.png) | ![日志](docs/screenshots/logs.png) |
| **设置** | **新建配置** |
| ![设置](docs/screenshots/settings.png) | ![新建配置](docs/screenshots/profile-editor.png) |

这些截图来自界面自带的演示数据（`frontend/dist/demo.js`，地址均为 RFC 5737 文档地址），普通启动时不会加载演示状态。

## 实现说明

### Windows 核心适配

主要改动位于 `internal/tun/tun_windows.go` 及若干 `*_windows.go` / 构建约束文件：

- **Wintun 数据面**：`wireguard-go/tun` 在 Windows 下用 Wintun 创建 L3 接口；`TUNDevice` 实现上游 `tun` 包期望的读写/关闭/MTU/双栈/策略路由接口。
- **IP Helper 配置**：用 `wireguard-windows/tunnel/winipcfg` 设置地址、MTU、接口 metric、路由与 DNS 无关的接口选项，不依赖 `netsh` 配地址；在建立默认路由前，把服务器 IP 的 `/32` 或 `/128` 绕行路由固定到物理网卡，避免回环。
- **IPv6**：`EnableDualStack` 用 `::/1` + `8000::/1`（或用户指定路由）把 IPv6 带入隧道；对出口不支持 IPv6 的 `dual/block` 策略，使用名为 `TiredVPN IPv6 Leak Protection` 的出站 Windows 防火墙规则阻断 IPv6。应用退出/断开时会删除该规则。
- **崩溃残留清理**：Wintun 适配器是持久的；每次创建时清理该适配器遗留的 IP/路由，避免上次崩溃留下的默认路由把整机断网。
- **Android 控制 socket**：Unix domain socket / `SCM_RIGHTS` 在 Windows 上不存在，因此控制 socket 相关文件添加 `!windows` 约束，`control_windows.go` 对共享调用点提供失败关闭的 stub；桌面路径不使用它。
- **服务器包**：将 `getrlimit`/`RUSAGE_SELF` 等仅在 Unix 可用的统计拆到带构建约束的文件，使 `go build ./...` 在本仓库通过。
- **嵌入式运行**：上游 `RunWithContext` 现在也包含 Windows 构建；代理模式收到信号后关闭 listener 并返回，而不是 `os.Exit(0)`。这一改动同时修复了 CLI 的正常退出路径。

### Windows 桌面外壳

- `main.go` / `app.go`：Wails v2 + WebView2。单实例锁、窗口控制、托盘、启动时自动连接、关闭到托盘。
- `internal/windowsapp`：
  - `controller.go`：会话生命周期、`Start`/`Stop`、日志汇聚、指标轮询（Prometheus `/metrics` 解析）、出口 IP 探测、优雅退出。
  - `sysproxy_windows.go`：WinINET 注册表读写、备份/恢复、修改通知广播。
  - `secrets_windows.go`：DPAPI `CryptProtectData` / `CryptUnprotectData`。
  - `osutil_windows.go`：管理员检测、Wintun 存在检查、开机启动注册表项。
- `tray_windows.go`：托盘菜单（显示/连接或断开/退出）和动态提示。
- `frontend/dist/`：零构建依赖的 HTML/CSS/JS 界面（无远程字体/脚本请求）。
- `scripts/make_icon.py`：生成 `build/windows/icon.ico` 与前端 favicon。

### 配置文件与日志

- 配置：`%APPDATA%\TiredVPN\config.json`（若该目录不可写，会依次回退到 `%LOCALAPPDATA%\TiredVPN`、`%TEMP%\TiredVPN`）。
- 日志：同目录下 `logs\tiredvpn.log`，界面保留最近 800 条事件，可搜索/筛选/导出。
- 密钥：`config.json` 中仅保存 `dpapi:` 前缀的密文；把配置复制到另一个 Windows 用户账号无法解密。
- 系统代理备份：配置内保存 `systemProxyBackup`，应用非正常退出后，下次启动如果发现代理仍指向本应用端口，会自动恢复备份。

## 从源码构建

要求：

- Windows 10/11 x64
- Go **1.26+**（本次构建使用 Go 1.27.5）
- [Wails CLI v2](https://wails.io/)（本次使用 v2.17.3）：`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3`
- WebView2 Runtime（用于运行界面）
- 仅 TUN 运行时需要：`wintun.dll` 0.14.1（x64），放到 `TiredVPN.exe` 同目录
- 生成安装包还需要 NSIS 3 的 `makensis.exe` 在 `PATH` 中（从 [nsis.sourceforge.io](https://nsis.sourceforge.io/) 下载；`scripts/build.ps1 -Installer` 会检查）。Wails 的 `-nsis` 不会自动下载 makensis。

```powershell
# 在仓库根目录
$env:CGO_ENABLED = "0"
go test ./internal/windowsapp -count=1 -timeout=90s

# 无安装包构建（前端已经是静态文件，-s 跳过 npm 构建）
wails build -s -skipbindings -nopackage -webview2 error -o TiredVPN.exe

# 把 Wintun 和许可放到可执行文件旁
Copy-Item .\assets\wintun\wintun.dll .\build\bin\wintun.dll
Copy-Item .\assets\wintun\WINTUN-LICENSE.txt .\build\bin\WINTUN-LICENSE.txt

# 一条命令跑测试、构建、打包便携 zip 和 Windows x64 安装包
.\scripts\build.ps1 -Installer
```

`assets/wintun/` 中已经带有 Wintun 0.14.1 的 x64 DLL 与二进制许可；`scripts/build.ps1` 会把它放到 `TiredVPN.exe` 旁并打包。升级 Wintun 时，替换该目录中的文件并重新运行脚本即可。

可选的真实节点冒烟测试（在已有配置时使用，不会把凭据写进仓库）：

```powershell
$env:TIREDVPN_LIVE_TEST = "1"
$env:TIREDVPN_LIVE_SERVER = "your-server.example:443"
$env:TIREDVPN_LIVE_SECRET = "..."
$env:TIREDVPN_LIVE_COVER = "www.cloudflare.com"
$env:TIREDVPN_LIVE_SNI = "www.cloudflare.com"
$env:TIREDVPN_LIVE_STRATEGY = "reality"
go test ./internal/windowsapp -run TestLiveTiredVPNConnectivity -v -count=1 -timeout=130s
```

## 测试与验证记录

- `go test ./internal/windowsapp`：通过（DPAPI 往返、配置持久化且不含明文密钥、链接解析/导入导出、设置校验、Prometheus 指标解析、出口 IP 解析、嵌入式核心取消后返回、代理模式启动/停止等）。
- **真实隧道测试**：使用现有 WSL 配置中的一台 TiredVPN 节点（通过环境变量传入，不写入仓库）运行 `TestLiveTiredVPNConnectivity` 通过：REALITY 完成握手并建立复用隧道，经本地 HTTP 代理探测到的出口 IP 与服务器地址一致，随后 `Stop()` 正常返回且进程未退出。
- **界面检查**：在 Chromium 中加载 `frontend/dist/index.html?demo=1`，逐页检查仪表盘、配置、策略、连接、日志、设置与新建配置弹窗，并验证了连接/断开、主题切换、设置开关+保存、重置等交互。演示模式会显示“界面演示”徽标，普通启动不会加载演示数据。
- **Windows 实机记录**：用户机器的 v1.11.9 日志确认 Wails/WebView2 窗口正常运行，TUN 模式曾成功完成 Wintun 配置、REALITY 握手和隧道建立。该日志同时暴露了上面 v1.11.10 修复的三个问题；v1.11.10 已重新构建并通过单元测试，但 TUN 的实机复测仍需在有管理员权限的桌面会话里下载新包后完成。
- 当前执行环境的注册表写入被沙箱拒绝，因此 `sysproxy_windows.go` 的“应用→读回→恢复”测试被跳过（测试代码保留在 `TIREDVPN_TEST_SYSTEM_PROXY=1` 开关后面）；请在有权限的普通桌面上验证系统代理开关。

## 已知边界

- 仅提供 Windows x64 构建；不包含 Android、WSL 或 Linux GUI。
- 没有 FlClash 的规则模式、全局/直连模式、订阅机场、按应用代理；TiredVPN 的模型是“一条自适应隧道”，UI 按此模型重新设计。流量策略由 TiredVPN 核心决定。
- 上游的 Android `ControlSocket`/`SCM_RIGHTS` 路径在 Windows 上不可用（也不需要在桌面路径上使用）。
- TUN 模式需要管理员；同时运行其他会修改默认路由的 VPN 时，路由优先级/绕行路由可能冲突，本项目未实现多 VPN 协调。
- 不提供自动更新或系统级服务；适合个人桌面使用。公开或局域网监听（`allowLan`）会把本地代理暴露给同网段设备，请只在明白风险时开启。
- 与上游相同的安全模型：部分抗 DPI 传输是伪装型（camouflage-only，不验证服务器证书），适合绕过阻断而非抵御有主动中间人的定向攻击；对服务器认证有要求时使用 REALITY/原生 uTLS 与 REALITY 服务端认证。请阅读上游的 [`docs/security.md`](https://github.com/tiredvpn/tiredvpn/blob/main/docs/security.md)。
- Wintun 适配器在异常退出后可能残留持久接口；v1.11.10 会在下次启动时复用真实的 TiredVPN 适配器，并清理其他遗留 TiredVPN 适配器上的旧地址/路由，但不会主动卸载 Wintun 驱动（这是全局驱动操作，交给系统/用户决定）。
- 自动化工具环境无法启动真实 Wails/WebView2 窗口；实际窗口的可运行性由用户机器上的上述实机日志确认。

## 目录结构

```text
tiredvpn-windows/
├─ main.go / app.go / app_windows.go / tray_windows.go   Windows 外壳（Wails）
├─ internal/windowsapp/                                 控制器、系统代理、DPAPI、指标、日志
├─ internal/tun/tun_windows.go                          Wintun TUN 适配
├─ frontend/dist/                                       FlClash 风格静态界面
├─ build/windows/                                       Wails 图标、manifest、NSIS 脚本
├─ dist/                                                本地打包输出（GitHub Releases 资产；不提交源码仓库）
├─ docs/screenshots/                                   界面截图
├─ scripts/build.ps1, make_icon.py                     构建辅助
├─ cmd/tiredvpn/                                        上游 CLI + 本仓库修正
└─ README.upstream.md / LICENSE                         上游说明与 AGPL-3.0
```

## 许可与致谢

- **TiredVPN**（AGPL-3.0）：核心协议实现、客户端/服务端代码与安全设计，https://github.com/tiredvpn/tiredvpn
- **FlClash**（GPL-3.0）：仅作为界面设计参考（仪表盘、圆角卡片、侧栏布局等）；本项目不复制其 Dart 代码，没有网络依赖其产物。https://github.com/concord-net/FlClash
- **Wails v2**（MIT）与 WebView2：桌面窗口与 Go↔JS 绑定。
- **wireguard-go / Wintun / winipcfg**（MIT / Wintun 二进制许可）：Windows TUN 数据面与 IP Helper 调用。
- 其余第三方 Go 模块的许可见 `go.mod` 与 `THIRD_PARTY_NOTICES.md`。

本仓库的新增代码与 TiredVPN 派生部分按 **GNU Affero General Public License v3.0** 发布，详见 `LICENSE`。若分发二进制，请同时保留本 README、`LICENSE`、`WINTUN-LICENSE.txt` 和 `THIRD_PARTY_NOTICES.md`。
