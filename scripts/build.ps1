param(
    [switch]$Installer,
    [switch]$SkipTests
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$env:CGO_ENABLED = "0"

$wintunDir = Join-Path $root "assets\wintun"
$binDir = Join-Path $root "build\bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null
Copy-Item (Join-Path $wintunDir "wintun.dll") (Join-Path $binDir "wintun.dll") -Force
Copy-Item (Join-Path $wintunDir "WINTUN-LICENSE.txt") (Join-Path $binDir "WINTUN-LICENSE.txt") -Force

if (-not $SkipTests) {
    Write-Host "==> go test ./internal/windowsapp"
    go test ./internal/windowsapp -count=1 -timeout=90s
    if ($LASTEXITCODE -ne 0) { throw "Go tests failed" }
}

$wails = Get-Command wails -ErrorAction SilentlyContinue
if (-not $wails) { throw "wails CLI not found. Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3" }
if ($Installer -and -not (Get-Command makensis -ErrorAction SilentlyContinue)) {
    throw "makensis.exe was not found in PATH. Install NSIS 3 and add its folder to PATH before using -Installer."
}

$wailsArgs = @("build", "-s", "-skipbindings", "-trimpath", "-webview2", "error", "-o", "TiredVPN.exe")
if ($Installer) { $wailsArgs += "-nsis" } else { $wailsArgs += "-nopackage" }
Write-Host "==> wails $($wailsArgs -join ' ')"
& $wails.Source @wailsArgs
if ($LASTEXITCODE -ne 0) { throw "Wails build failed" }

Copy-Item (Join-Path $wintunDir "wintun.dll") (Join-Path $binDir "wintun.dll") -Force
Copy-Item (Join-Path $wintunDir "WINTUN-LICENSE.txt") (Join-Path $binDir "WINTUN-LICENSE.txt") -Force

$dist = Join-Path $root "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null
$stage = Join-Path $root ".build\portable\TiredVPN-1.11.10"
if (Test-Path (Join-Path $root ".build\portable")) {
    Remove-Item (Join-Path $root ".build\portable") -Recurse -Force
}
New-Item -ItemType Directory -Force -Path $stage | Out-Null
Copy-Item (Join-Path $binDir "TiredVPN.exe") $stage -Force
Copy-Item (Join-Path $binDir "wintun.dll") $stage -Force
Copy-Item (Join-Path $binDir "WINTUN-LICENSE.txt") $stage -Force
Copy-Item (Join-Path $root "LICENSE") (Join-Path $stage "LICENSE.txt") -Force
Copy-Item (Join-Path $root "README.md") $stage -Force
Copy-Item (Join-Path $root "THIRD_PARTY_NOTICES.md") $stage -Force
New-Item -ItemType Directory -Force -Path (Join-Path $stage "docs\screenshots") | Out-Null
Copy-Item (Join-Path $root "docs\screenshots\*.png") (Join-Path $stage "docs\screenshots") -Force

$zip = Join-Path $dist "TiredVPN-1.11.10-portable.zip"
if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path $stage -DestinationPath $zip -CompressionLevel Optimal
Write-Host "Portable archive: $zip"

if ($Installer) {
    $installerFile = Get-ChildItem $binDir -Filter "*installer*.exe" | Sort-Object LastWriteTime -Descending | Select-Object -First 1
    if (-not $installerFile) { throw "Wails reported success but no installer was found in build/bin" }
    $target = Join-Path $dist "TiredVPN-1.11.10-setup.exe"
    Copy-Item $installerFile.FullName $target -Force
    Write-Host "Installer: $target"
}

Write-Host "Done. Executable: $(Join-Path $binDir 'TiredVPN.exe')"
