# Third-party notices

TiredVPN for Windows is based on TiredVPN v1.11.9. The upstream project and this
derivative are distributed under the GNU Affero General Public License v3.0; see
`LICENSE` and `README.upstream.md`.

## Design reference

- **FlClash** — GPL-3.0 — https://github.com/concord-net/FlClash
  Used as a visual/design reference only (dashboard, rounded cards, sidebar
  layout). No FlClash source code is included in this repository.

## Libraries linked into the Go binaries

- **TiredVPN** — AGPL-3.0 — https://github.com/tiredvpn/tiredvpn
- **Wails v2** — MIT — https://github.com/wailsapp/wails
- **go-webview2** — MIT — https://github.com/wailsapp/go-webview2
- **wireguard-go (tun)** — MIT — https://git.zx2c4.com/wireguard-go
- **winipcfg (wireguard-windows)** — MIT — https://git.zx2c4.com/wireguard-windows
- **energye/systray** — Apache-2.0 — https://github.com/energye/systray
- **go-quic / quic-go** — MIT — https://github.com/quic-go/quic-go
- **uTLS** — BSD-3-Clause — https://github.com/refraction-networking/utls
- **go-toml/v2** — MIT — https://github.com/pelletier/go-toml
- **smux** — MIT — https://github.com/xtaci/smux
- **go-redis** — BSD-2-Clause — https://github.com/redis/go-redis
- **google/uuid** — BSD-3-Clause — https://github.com/google/uuid
- **go-qrcode** — MIT — https://github.com/skip2/go-qrcode
- **stretchr/testify** — MIT — https://github.com/stretchr/testify
- **vishvananda/netlink** (vendored under `third_party/netlink`) — Apache-2.0 — https://github.com/vishvananda/netlink
- **golang.org/x/crypto, x/net, x/sys, x/sync, x/text** — BSD-3-Clause — https://cs.opensource.google/go/x

The complete module list and versions are recorded in `go.mod` / `go.sum`.
Transitive dependencies retain their respective licenses.

## Bundled Windows data-plane binary

**Wintun 0.14.1** — Copyright (C) 2017-2021 WireGuard LLC.
The `wintun.dll` file is redistributed under the *Prebuilt Binaries License* that
ships with the Wintun archive; a copy is installed as `WINTUN-LICENSE.txt` next
to the executable and is also kept in `build/bin/WINTUN-LICENSE.txt`.
Project home: https://www.wintun.net/

## Runtime

The application uses the system-installed **Microsoft Edge WebView2 Runtime**.
It is not bundled in this repository. WebView2 is a Microsoft product governed
by Microsoft's own license terms; download page:
https://developer.microsoft.com/microsoft-edge/webview2/

## Fonts

The UI uses locally installed Windows system fonts (Segoe UI Variable, Segoe UI,
Microsoft YaHei UI and Cascadia Mono / Consolas). No web fonts are fetched or
redistributed.
