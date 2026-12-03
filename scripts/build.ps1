# scripts/build.ps1 - run from the project root
$ErrorActionPreference = "Stop"

# Version from the latest tag. If HEAD is past the tag, append the short commit hash.
$version = (git describe --tags --always --dirty) -replace '^v', ''
$commit  = git rev-parse --short HEAD
$built   = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$flags   = "-X main.version=$version -X main.commit=$commit -X main.date=$built"

$dist = "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

# Windows desktop (cgo on, GUI subsystem, no console window)
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "1"
go build -ldflags "-H=windowsgui -s -w $flags" `
  -o "$dist/pricewatch-desktop-$version.exe" ./cmd/desktop
if ($LASTEXITCODE -ne 0) { throw "desktop build failed" }

# Linux headless (no cgo, runs on the VPS)
$env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -ldflags "-s -w $flags" `
  -o "$dist/pricewatch-headless-$version-linux-amd64" ./cmd/headless
if ($LASTEXITCODE -ne 0) { throw "headless build failed" }

# Android APK, arm64 only, release mode (needs the Android SDK and NDK)
$env:GOOS = "windows"; $env:CGO_ENABLED = "1"
Push-Location cmd/android
fyne package -os android/arm64 --release -app-id com.pricewatch.android -name Pricewatch `
  -app-version $version -icon ../desktop/icon.png
$apk = $LASTEXITCODE
Pop-Location
if ($apk -eq 0) {
    Move-Item -Force cmd/android/Pricewatch.apk "$dist/pricewatch-android-$version-arm64.apk"
} else {
    Write-Warning "android build failed, APK skipped"
}

Write-Host "Built $version ($commit) into $dist/"