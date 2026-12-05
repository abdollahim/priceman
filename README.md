# Pricewatch

Fetches live Iranian market prices (currency, gold, coins, crypto), performance
charts and new car prices from tgju.org and digikalacars.com. It shows prices
on Windows and Android and sends scheduled messages to Telegram or Bale.

## Features
- Desktop app (Windows, Fyne): tables, icons, tray, change notifications
- Android app: all sources grouped by section, Settings to choose which sources and items to show, refresh on demand- Headless service: clock-aligned price messages per recipient
- Scheduled performance charts as grid images, per coin or metal
- Scheduled car price list from the catalog API, cheapest first, split into messages of 10
- Telegram or Bale, selected in `config.json`
- Skip days and daily active hours, applied to every message
- One fetch cycle collects prices, charts and cars together; scheduled messages never fetch
- Optional file logging
- `-v` or `-version` prints the version, commit and build time (headless and desktop console builds)

## Build

### Easiest: the build script

From the project root, the script builds every platform for the current commit and
reads the version from git:

    powershell -ExecutionPolicy Bypass -File .\build.ps1

Output goes to `dist\`, named with the version, for example
`pricewatch-desktop-0.14.0.exe`, `pricewatch-headless-0.14.0-linux-amd64` and
`pricewatch-android-0.14.0.apk`. The Android step is skipped with a warning if the
Android SDK and NDK are not set up.

To build a single platform yourself, use the commands below. The version is optional:
leave out `-X main.version=...` and the binary reports `dev`.

### Windows desktop only

Needs gcc (MinGW-w64) for cgo:

    go build -ldflags "-H=windowsgui -s -w" -o pricewatch-desktop.exe ./cmd/desktop

### Linux headless only (server)

No cgo needed:

    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w" -o pricewatch-headless ./cmd/headless

### Android only

Needs the Android SDK and NDK. Easiest from the project root with the build script,
which also fills in the version, commit and build time shown in the app's Settings:

    powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1

The output is `dist\pricewatch-android-<version>-arm64.apk`.

To package by hand (the About text in Settings will show `dev`):

    cd cmd/android
    fyne package -os android/arm64 --release -app-id com.pricewatch.android -name Pricewatch -app-version 0.15.0 -icon ../desktop/icon.png

The APK is built for arm64, which covers most Android phones from about 2017 onward.
32-bit-only devices are not supported by this build.

## Configuration

Copy `config.example.json` to `config.json` and fill in:

- `telegram.provider`: `"telegram"` or `"bale"`. Selects the Bot API host.
- `telegram.api_base`: optional override of the API host, empty by default
- `telegram.token`: bot token for the selected provider
- `telegram.recipients`: each with `chat_id`, `interval_minutes`, `charts` and `cars` flags
- `interval_minutes`: how often data is fetched from the sources
- `chart_schedule`: `enabled`, `times` (for example `["10:00", "22:00"]`) and `timezone`
- `cars`: `enabled`, `url` (catalog API), `limit`, `times` and `timezone`
- `skip_days`: weekdays with no messages, for example `["friday"]`
- `active_hours`: `enabled`, `start`, `end` and `timezone`. Messages are sent only inside this window, for example `"07:00"` to `"23:00"`
- `log` section for file logging

A Bale token only works with Bale, and a Telegram token only with Telegram.

`config.json` is git-ignored because it contains secrets. Never commit it.

The Android app does not use `config.json`. Its sources are built into the app, and it
holds no token.

## Run on Windows

Run `pricewatch-desktop.exe` from the folder that contains `config.json`.
The window title shows the version, commit and build time.
To start it with Windows, put a shortcut to the exe in `shell:startup` and set
the shortcut's "Start in" folder to the install folder.

## Run on Android

Install the APK from the GitHub release (or `dist\`) on your phone, open Pricewatch and tap
Refresh. Allow installation from the app you used to open the file if Android asks.

Tap **Settings** to choose which sources and items to show. Untick an item or a whole
section, then go Back and tap Refresh. Your choices stay on the phone, and **Reset to defaults**
restores the full list. The About text at the bottom of Settings shows the version, commit and build time.

When you open the app, it shows the last saved prices straight away and fetches new ones only if they are older than the refresh interval you chose in Settings (10, 30 or 60 minutes). Refresh can be used once every 3 minutes.

## Linux server setup

These steps set up the headless service under systemd.

### 1. Create the service user and directories

    sudo useradd --system --no-create-home --shell /usr/sbin/nologin pricewatch
    sudo mkdir -p /opt/pricewatch /var/log/pricewatch
    sudo chown pricewatch:pricewatch /var/log/pricewatch

### 2. Install the binary and config

Copy the Linux build and your `config.json` to the server, then:

    sudo mv pricewatch-headless /opt/pricewatch/pricewatch-headless
    sudo mv config.json /opt/pricewatch/config.json
    sudo chown pricewatch:pricewatch /opt/pricewatch/pricewatch-headless /opt/pricewatch/config.json
    sudo chmod 755 /opt/pricewatch/pricewatch-headless
    sudo chmod 600 /opt/pricewatch/config.json

Confirm the binary is the Linux build for this machine:

    file /opt/pricewatch/pricewatch-headless   # must say ELF 64-bit ... x86-64
    uname -m                                    # x86_64 for the build above

Check that it runs as the service user:

    sudo -u pricewatch /opt/pricewatch/pricewatch-headless -version

### 3. Install the systemd unit

Create `/etc/systemd/system/pricewatch.service`:

    [Unit]
    Description=Pricewatch notifier
    After=network-online.target
    Wants=network-online.target

    [Service]
    Type=simple
    User=pricewatch
    Group=pricewatch
    WorkingDirectory=/opt/pricewatch
    ExecStart=/opt/pricewatch/pricewatch-headless
    Restart=on-failure
    RestartSec=30
    NoNewPrivileges=true
    ProtectSystem=strict
    ReadWritePaths=/var/log/pricewatch
    PrivateTmp=true

    [Install]
    WantedBy=multi-user.target

Then enable and start it:

    sudo systemctl daemon-reload
    sudo systemctl enable --now pricewatch
    sudo systemctl status pricewatch

### 4. Logs

The service writes to the path set in `log.path` in `config.json`. On the server use:

    "log": { "enabled": true, "path": "/var/log/pricewatch/service.log" }

Watch it:

    sudo tail -f /var/log/pricewatch/service.log
    sudo journalctl -u pricewatch -f

### 5. Updating

Build a new Linux binary, copy it over, and restart:

    sudo mv pricewatch-headless /opt/pricewatch/pricewatch-headless
    sudo chown pricewatch:pricewatch /opt/pricewatch/pricewatch-headless
    sudo chmod 755 /opt/pricewatch/pricewatch-headless
    sudo systemctl restart pricewatch

### Troubleshooting

- **`status=203/EXEC` in `systemctl status`:** systemd can't run the binary. Check that
  `/opt/pricewatch/pricewatch-headless` exists, is executable (`chmod 755`), and is the
  Linux build (`file` must say `ELF ... x86-64`). A Windows `PE32+` file causes this error.
- **`Failed to load environment files` or `Failed to spawn`:** the unit still has an
  `EnvironmentFile=` line. Remove it; the token is read from `config.json`.
- **Empty log file:** the service failed before logging started. Read `journalctl -u pricewatch -n 50`.
- **Permission errors on the log:** `ls -ld /var/log/pricewatch` must be owned by `pricewatch`.
- **Telegram "connection refused" or timeouts:** the server can't reach the provider's API.
  Check outbound access to `api.telegram.org` (or `tapi.bale.ai` for Bale) from the server.

## Versions

See [CHANGELOG.md](CHANGELOG.md). Releases from v0.5.0 on include the binaries built for
that tag; v0.1.0 and v0.8.0 are notes-only. Each GitHub release lists its changes and
attaches the built files.

## License

Private project. All rights reserved.