# Pricewatch

Fetches live Iranian market prices (currency, gold, coins, crypto) from tgju.org,
shows them in a Windows desktop window, and sends summaries to Telegram.

## Features
- Desktop app (Fyne): tables, icons, tray, change notifications
- Headless service: periodic Telegram messages to multiple recipients
- All settings in `config.json`
- Optional file logging

## Build

Desktop (Windows, needs gcc/MinGW-w64 for cgo):

    go build -ldflags "-H=windowsgui -s -w" -o pricewatch-desktop.exe ./cmd/desktop

Headless (Linux server, no cgo):

    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o pricewatch-headless ./cmd/headless
    
golang.org/x/image is required and is fetched automatically by go build.

## Configuration
Copy `config.example.json` to `config.json` and fill in:
- `telegram.token`, `telegram.recipients`
- `interval_minutes` (collection cadence)
- `log` section for file logging

`config.json` is git-ignored because it contains secrets.

## Versions
See [CHANGELOG.md](CHANGELOG.md).