# Priceman Roadmap

Status key: ✅ done · 🟡 in progress · ⬜ planned

Current release: **v0.16.6**. Platforms: Linux headless service (VPS), Windows desktop, Android.

Rule: one sub-version at a time. Each sub-version is one release with its own changelog section.
Items move to section 1 when their release is tagged.

---

## 1. Done

### 1.1 Core data (`internal/core`)
- ✅ Fetch and parse tgju pages (currency, gold, coins, crypto) by `data-market-nameslug`
- ✅ Persian and Arabic digit normalization
- ✅ Per-item errors, retry on HTTP 5xx
- ✅ Crypto 24h high/low parsing (in the model; not yet shown everywhere)
- ✅ Performance chart series parser (`FetchSeries`, Highcharts data block)
- ✅ Car catalog from digikalacars JSON API (`FetchCars`), with condition, stock, body type, seats, colors
- ✅ Logging with independent `debug` and file switches
- ✅ Retry on timeouts and dropped connections, not only HTTP 5xx (v0.16.1)

### 1.2 Telegram / Bale delivery (`internal/notify`, `cmd/headless`)
- ✅ Price message formatter with footer (updated / next)
- ✅ Telegram and Bale through one provider switch (`provider`, `api_base`)
- ✅ Per-recipient flags: `interval_minutes`, `charts`, `cars`
- ✅ Clock-aligned price messages per recipient (for example 08:00, 09:00)
- ✅ Performance charts as 2×2 grid images with group titles and axis labels
- ✅ Scheduled charts (`chart_schedule.times`) and car list (`cars.times`) in a time zone
- ✅ Car list split into messages of 10, numbered across parts
- ✅ Retries on upload and send errors; a failed part does not stop the others
- ✅ Skip days (`skip_days`) and active hours (`active_hours`), applied to all messages
- ✅ Single snapshot cycle: prices, charts and cars are fetched together; sends never fetch
- ✅ Fetches paced one source at a time with random gaps (v0.16.5)
- ✅ Named recipients, shown in logs (v0.16.6)
- ✅ Consistent digit grouping in charts, captions and app values (v0.16.7)

### 1.3 Headless service (VPS)
- ✅ Linux amd64 build without cgo; systemd unit; log file
- ✅ `-version` and `-v` flags print version, commit and build time
- ✅ Build metadata injected with `-X` from git

### 1.4 Desktop app (`cmd/desktop`, Windows)
- ✅ English LTR layout with sections, Live/Low/High/Time tables
- ✅ Per-item icons (flags, coin and medal vectors, crypto circles)
- ✅ Crypto grid with USD and rial, two coins per row
- ✅ Auto refresh on `interval_minutes`, Refresh button with busy state and cooldown
- ✅ System tray (Show, Refresh, Quit), hide on close
- ✅ Windows notifications on value change
- ✅ Status line with updated and next times
- ✅ Window title shows version, commit and build time (v0.14.1)
- ✅ Desktop app ID and visible text renamed to Priceman (v0.16.4)

### 1.5 Android app (`cmd/android`)
- ✅ Fyne app builds to APK through the build script
- ✅ Refresh button and last-updated time
- ✅ Shares `core` and `notify` with the other apps
- ✅ APK attached to GitHub releases
- ✅ Shows all sources grouped by section, with Persian titles (v0.14.0)
- ✅ Unavailable rows for failed items (v0.14.0)
- ✅ Crypto rows show USD and rial (v0.14.0)
- ✅ Persian section titles render on device (v0.14.0)
- ✅ Value column wraps instead of running off the screen (v0.14.1)
- ✅ Version metadata in the build (v0.14.1; visible in the app from v0.15.0)
- ✅ arm64 release APK in release mode, about 30 MB (v0.14.2)
- ✅ Settings: check or uncheck each source and item, stored in app preferences (v0.15.0)
- ✅ Reset to defaults in settings (v0.15.0)
- ✅ About shows version, commit and build time (v0.15.0)
- ✅ Last-updated time and age shown from the stored snapshot on open (v0.16.0)
- ✅ Fetch on open only when the snapshot is older than the interval (v0.16.0)
- ✅ Refresh interval setting: 10, 30 or 60 minutes (v0.16.0)
- ✅ Manual Refresh limited to once every 3 minutes, with countdown (v0.16.0)
- ✅ Last good values kept and marked "(stale)" when a fetch fails (v0.16.1)
- ✅ Status line names the sources that failed in the last fetch (v0.16.1)

### 1.6 Release and repo
- ✅ Git tags v0.1.0 and v0.5.0 to v0.16.7; GitHub releases for each
- ✅ `build.ps1` builds desktop, headless and Android for the current commit
- ✅ `publish.ps1` builds and publishes only unpublished tags, from each tag's commit
- ✅ Release notes with the changelog section, commit, build time, SHA-256 checksums and compare link (v0.16.2)
- ✅ `publish.ps1 -NotesOnly` rewrites notes of existing releases without rebuilding (v0.16.2)
- ✅ Secrets kept out of the repo (`config.json` ignored); history scanned for tokens and chat IDs
- ✅ Public repo; private contact email in git identity
- ✅ Renamed to Priceman; new asset names (v0.16.3)

---

## 2. Next up (near term)

Each block is one release, in order. Finished releases are removed from here and recorded in section 1 and in `CHANGELOG.md`.

### v0.17.0: Server snapshot endpoint (VPS hub)
- ⬜ Read-only HTTPS endpoints: `/v1/health` and `/v1/snapshot`
- ⬜ Snapshot JSON carries a `schema` version and a `generated_at` time, so apps can detect changes
- ⬜ `server` config block: enabled, listen address, read token; HTTPS is provided by a reverse proxy (for example Caddy)
- ⬜ Bearer read token, compared in constant time; rotating it is a config change
- ⬜ Per-token and per-IP rate limit
- ⬜ Health reports snapshot age and the last error per source
- ⬜ Per-device daily quota for snapshot reads and file downloads (keyed on a random device ID, not on IP alone)
- ⬜ Global daily bandwidth budget for the mirror; requests over budget get HTTP 429 with a retry time

### v0.17.1: Signed requests and encrypted responses
- ⬜ Each request carries a timestamp and a random nonce, signed with HMAC-SHA256 over method, path, timestamp and nonce
- ⬜ Requests outside a ±60 second window are rejected; nonces are cached so a captured request cannot be replayed
- ⬜ Snapshot response encrypted with AES-GCM; the client decrypts it in memory only
- ⬜ Documented limit: any key shipped inside the APK can be extracted. This raises the effort for scraping and blocks simple replay; rate limits and revocation are the real controls

### v0.17.2: Release mirror on the server
- ⬜ Scheduled check of GitHub releases (interval in server config)
- ⬜ Download new assets to `releases/<version>/` and verify each file against the SHA-256 digest from the GitHub API
- ⬜ `latest` pointer updated only after verification
- ⬜ Keep the newest N versions (configurable), prune older ones
- ⬜ `/v1/release/latest`: version, notes summary, file names, sizes and SHA-256 values
- ⬜ `/v1/release/files/<name>`: serves a mirrored file
- ⬜ Downloads served through a CDN with long cache lifetimes; each version's files are immutable
- ⬜ Per-device daily download limit (for example 3 files per day)

### v0.17.3: Usage logs and statistics (server)
- ⬜ Random device ID per install, generated on first launch and stored in app preferences; sent with each request, never used as a secret
- ⬜ Access log when debug is enabled, rotated; fields: time, endpoint, client IP, device ID, app version, platform, OS version, result
- ⬜ Daily aggregated statistics: unique devices, versions in use, platforms and endpoint use. Counts only, no per-request history kept
- ⬜ Desktop uses a random install ID too; no hardware fingerprint is collected
- ⬜ Privacy policy item: what is logged, how long IPs are kept, and how to opt out of statistics

### v0.18.0: Android source setting (Server, Direct, Auto)
- ⬜ Server address is a DNS name built into the app (for example `dl.priceman.ir`); when the server IP changes, only the DNS record changes, not the app
- ⬜ Settings: Auto, Server or Direct
- ⬜ Auto uses the server, and falls back to Direct when the server is unreachable or its snapshot is older than three intervals
- ⬜ Status line shows the source used

### v0.18.1: Android update check (notify only)
- ⬜ Check once a day on start, and on "Check for updates" in Settings
- ⬜ Compare the installed version with `/v1/release/latest`
- ⬜ Dialog shows the new version, a short summary and a Download button
- ⬜ First version opens the file URL in the browser; the app never downloads or installs by itself
- ⬜ Verify the SHA-256 of a downloaded APK before the user opens it (requires an in-app download step)
- ⬜ Store build flag turns the update check off

### v0.19.0: Desktop source setting and update check
- ⬜ Same source choice as Android (Auto, Server, Direct)
- ⬜ Same update check; the dialog downloads the exe to the Downloads folder, verifies SHA-256 and opens the folder
- ⬜ The running program is never replaced by itself

### v0.20.0: Price alerts
- ⬜ Per-item alert thresholds (for example USD crosses 300 or 350 thousand toman)
- ⬜ Detect a crossing between two snapshots (above or below)
- ⬜ Device notification on crossing, once per crossing, not repeated every refresh
- ⬜ Alert list in settings; enable or disable each alert

### v0.20.1: Change indicators on values (all apps)
- ⬜ Compare each new value with the latest stored snapshot value
- ⬜ Show an arrow up or down next to the value when it changed (Android, desktop, and the Telegram price message)
- ⬜ Show the previous value on hover (desktop) or as a small line under the value (Android)
- ⬜ Flash the whole value section green (rise) or red (fall) once when a new fetch changes it, then return to normal
- ⬜ Changes under a small threshold (for example 0.05%) show no arrow, to avoid noise from rounding
- ⬜ Respect the reduced-motion system setting: no flash, arrow only

### v0.21.0: Modern Android UI (after server work)
- ⬜ Custom theme: dark and light following the system, type scale, spacing rules
- ⬜ Bottom navigation: Prices, Charts, Cars, Settings
- ⬜ Cards per section with a clear value column and change indicators
- ⬜ Pull to refresh; loading placeholders instead of blank screens
- ⬜ Friendly status text ("Updated 2 min ago")
- ⬜ App icon set at all densities, splash screen
- ⬜ Decision recorded: Fyne custom look (default) or native Kotlin UI for the store version

### v0.22.0: Android TV app
- ⬜ Separate build target for Android TV, Android 11 (API 30) or later
- ⬜ Leanback launcher entry and a TV-friendly layout: large text, focus highlight, D-pad navigation
- ⬜ Reuses the same snapshot and source logic (Auto, Server, Direct) from the phone app
- ⬜ No settings screen on TV beyond source choice and refresh interval; selection stays on the phone
- ⬜ Decision recorded: separate APK from the phone build, released from the same tag

---

## 3. Later

### Server: generic sources
- ⬜ Source adapter interface on the server: HTML by element (today's tgju), JSON API by path, each mapped to the snapshot schema
- ⬜ Per-source configuration on the server: enable, disable and map each item without changing code
- ⬜ Conformance tests per adapter, using saved pages or responses
- ⬜ Source health per adapter: last success, last error, shown in `/v1/health`
- ⬜ Schema versioning, so a new source field does not break old apps

### Server: operations
- ⬜ Health log line per cycle (sources ok / failed)
- ⬜ Hot-reload of server config on change, or a documented restart
- ⬜ Backups of the mirror directory and config
- ⬜ Monitoring of the health endpoint from outside the VPS

### Android background and battery
- ⬜ Background refresh with Android WorkManager (periodic, minimum 15 minutes by OS rule)
- ⬜ Constraints: only when the network is connected; skip when battery is low
- ⬜ Respect `active_hours` and `skip_days` on the device too
- ⬜ Batch the fetch: one network call per cycle, reuse the snapshot for the UI and alerts
- ⬜ Back off after repeated failures instead of retrying each cycle
- ⬜ Measure battery use on a real device before enabling it by default

### Android charts and cars
- ⬜ Charts screen: performance grid images, per group
- ⬜ Cars screen: cheapest list with condition, stock, colors; pull to refresh
- ⬜ Image and list loading with caching in the app's private storage

### Android store readiness
- ⬜ Visual design details are in v0.21.0; this block covers only what the store needs
- ⬜ Persian UI language option; right-to-left layout for Persian labels
- ⬜ Launcher name and metadata: app-id, version code, version name
- ⬜ Store build flag: no update check, no direct APK download, store update path only
- ⬜ Release signing with a keystore kept outside the repo (never committed)
- ⬜ Privacy policy for the app: settings stay on the device, and what the server logs (see v0.17.3)
- ⬜ Google Play listing: screenshots, description, content rating, data safety form
- ⬜ Target SDK and permissions review (only `INTERNET`, plus notification permission on Android 13+)
- ⬜ Test on several devices and Android versions; crash reporting off by default
- ⬜ Turn off cloud backup of app data (`allowBackup=false`); needs manifest support in the packager

### Legal and data use (before any public distribution of data)
- ⬜ Review the terms of use of tgju.org and digikalacars.com for redistribution through your own server and apps
- ⬜ Decide whether the server API is public, token-gated, or limited to your own apps

### Desktop
- ⬜ Settings window: per-item checkboxes, writing `enabled` back to `config.json` with `json.MarshalIndent`
- ⬜ Settings for alert thresholds, matching Android
- ⬜ Show crypto 24h high and low in the desktop table
- ⬜ Persian UI option; nicer card and typography styling

### Headless service
- ⬜ Optional `-config` flag to choose the config path

### Security (all platforms)
- ⬜ Validate every config value on load (URLs must be https, interval minimum, time formats)
- ⬜ Reject unknown or missing fields where they matter, and report them in the log
- ⬜ Check that the config file is not world-readable on Linux and Windows
- ⬜ Verify downloaded data size and content type before parsing (partly done with body limits)
- ⬜ Dependency review: `go list -m -u all` and `govulncheck` before each release
- ⬜ Token rotation procedure, and a way to revoke one token without changing the others

### Release process
- ⬜ CI workflow: build and test on every push (GitHub Actions)
- ⬜ Unit tests for parsers (tgju rows, digikalacars JSON, Highcharts block) using saved sample pages
- ⬜ Changelog entries written before tagging, checked by a script

---

## 4. Security design

Goal: a user cannot change behavior by editing files on the device, the app holds no secrets that matter, and the server data is not free to scrape.

- **No secrets on the phone for messaging.** The phone never holds a bot token or chat ID. Telegram and Bale sending stays on the VPS.
- **Settings in private app storage.** Preferences live in the app sandbox, not in a file a user can open. Done in v0.15.0; values are not encrypted, so a rooted device can read them.
- **Validated input.** Settings are read through typed code with allow-lists: only source and item IDs from `defaultConfig()` are read, and unknown keys are ignored.
- **Signed APK.** Release builds use one keystore, kept outside the repo. Updates must be signed by the same key.
- **Minimal permissions.** `INTERNET`, plus `POST_NOTIFICATIONS` on Android 13+. Install permission only if the in-app installer is ever added.
- **No cleartext traffic.** All sources and the server are HTTPS; the network security config refuses cleartext.
- **Server address by name.** The app uses a DNS name. The server IP never appears in the app or the repo.
- **Server data in transit and in the response.** TLS for transport (v0.17.0), signed requests and encrypted responses (v0.17.1). The key in the APK can be extracted, so this limits casual scraping and replay; it does not stop a determined reverse engineer.
- **Read-only server API for apps.** Apps can only read. Nothing in the app can change server state.
- **Checksums before install.** Downloaded files are verified against the SHA-256 digest from the server manifest before they are opened.
- **Abuse limits.** Per-device quotas, a global bandwidth budget, and CDN caching for downloads (v0.17.0 to v0.17.2).
- **Random IDs, not fingerprints.** Devices and desktop installs use a random ID for quotas and statistics. No hardware fingerprint is collected.
- **No exported components** unless required.
- **Safe parsing.** Unexpected HTML or JSON fails cleanly; a bad response never overwrites the last good snapshot.
- **No debug logging of settings or responses** in release builds. Release mode is used for the APK since v0.14.2. Server access logs are written only when debug is on, and are rotated.
- **Rooted devices.** The app cannot fully stop a rooted device from editing its sandbox or reading its keys. The design limits the damage: no messaging secrets are stored there, and the data is display data only.
- Source requests are paced and spread out; one stable user agent is used, rotation is not used.

---

## 5. Decisions to make

1. **Alert scope:** per item only, or also per percent change?
2. **Background refresh:** WorkManager (battery-friendly, OS-chosen times) or exact alarms (with a battery warning)?
3. **Store target:** Google Play only, or also direct APK download from GitHub?
4. **Language:** English only for store v1, or Persian UI from the start?
5. **32-bit devices:** keep arm64 only, or add a separate armv7 APK as a second file?
6. **Server access:** public read API, token-gated, or only for your own apps?
7. **Server behind a CDN proxy** (for example Cloudflare, which also hides the origin IP), or direct to the VPS?
8. **Update notes in the app:** show the full changelog section, or only the first lines?
9. **Android UI approach:** Fyne custom look, or a native Kotlin UI for the store version?
10. **Statistics opt-out:** is it opt-in, or opt-out with a clear switch in settings?
11. TV app store target (Google Play for TV, or sideload only).

---

## 6. Keeping this file current

When a release is tagged, in the same commit:
1. Move its finished items into section 1 under the right platform, with `(vX.Y.Z)`.
2. Delete its block from section 2.
3. Add the matching entry to `CHANGELOG.md`.
4. Update the "Current release" line and the tag range in section 1.6.