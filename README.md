# Pricewatch

Fetches live Iranian market prices (currency, gold, coins, crypto) and charts
from tgju.org, plus new car prices from digikalacars.com. It shows them in a
Windows desktop window and sends scheduled summaries to Telegram or Bale.

## Features
- Desktop app (Fyne): tables, icons, tray, change notifications
- Headless service: clock-aligned price messages per recipient
- Scheduled performance charts (grid images per coin or metal)
- Scheduled car price list, cheapest first, split into messages of 10
- Telegram or Bale, selected in `config.json`
- All data fetched in one snapshot cycle; scheduled messages never fetch
- Optional file logging
- `-v` flag prints the version

## Build

Requirements: Go 1.22 or newer. `golang.org/x/image` is fetched automatically by `go build`.

Desktop (Windows, needs gcc/MinGW-w64 for cgo):

    go build -ldflags "-H=windowsgui -s -w -X main.version=0.12.0" -o pricewatch-desktop.exe ./cmd/desktop

Headless (Linux server, no cgo):

    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=0.12.0" -o pricewatch-headless ./cmd/headless

Or use the build script, which reads the version from the latest git tag:

    powershell -ExecutionPolicy Bypass -File .\build.ps1

## Configuration

Copy `config.example.json` to `config.json` and fill in:

- `telegram.provider`: `"telegram"` or `"bale"`. Selects the Bot API host.
- `telegram.api_base`: optional override of the API host, empty by default
- `telegram.token`: your bot token for the selected provider
- `telegram.recipients`: each with `chat_id`, `interval_minutes`, `charts`, and `cars` flags
- `interval_minutes`: how often data is fetched from the sources
- `chart_schedule` and `cars` blocks: fixed send times and time zone
- `log` section for file logging

A Bale token only works with Bale, and a Telegram token only with Telegram.

`config.json` is git-ignored because it contains secrets. Never commit it.

## Run

Headless:

    ./pricewatch-headless

Desktop: run `pricewatch-desktop.exe` from the folder that contains `config.json`.

## Versions

See [CHANGELOG.md](CHANGELOG.md). Each release on GitHub includes the binaries built for that tag.

## License

Private project. All rights reserved.