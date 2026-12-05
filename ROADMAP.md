# Pricewatch Roadmap

Status key: ✅ done · 🟡 in progress · ⬜ planned

Current release: **v0.15.0**. Platforms: Linux headless service (VPS), Windows desktop, Android.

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

### 1.6 Release and repo
- ✅ Git tags v0.1.0 and v0.5.0 to v0.15.0; GitHub releases for each
- ✅ `build.ps1` builds desktop, headless and Android for the current commit
- ✅ `publish.ps1` builds and publishes only unpublished tags, from each tag's commit
- ✅ Secrets kept out of the repo (`config.json` ignored); history scanned for tokens and chat IDs
- ✅ Public repo; private contact email in git identity

---

## 2. Next up (near term)

Each block is one release, in order. Finished releases are removed from here and
recorded in section 1 and in `CHANGELOG.md`.

### v0.16.0: Android, snapshot, interval and manual refresh
- ⬜ Show "last updated" from the stored snapshot when the app opens
- ⬜ Fetch on open only if the snapshot is older than the interval
- ⬜ Manual Refresh with a minimum gap (at least 3 minutes); button disabled and shows the wait time
- ⬜ Interval setting for background refresh (see battery rules below)

### v0.17.0: Android, price alerts
- ⬜ Per-item alert thresholds (for example USD crosses 300 or 350 thousand toman)
- ⬜ Detect a crossing between two snapshots (above or below)
- ⬜ Device notification on crossing, once per crossing, not repeated every refresh
- ⬜ Alert list in settings; enable or disable each alert

---

## 3. Later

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

### Android UI and store readiness
- ⬜ Visual design: app bar, cards per section, dark and light theme that follows the system
- ⬜ Persian UI language option; right-to-left layout for Persian labels
- ⬜ App icon set at all densities; splash screen
- ⬜ Launcher name and metadata: app-id, version code, version name
- ⬜ Release signing with a keystore kept outside the repo (never committed)
- ⬜ Privacy policy: the app stores settings on the device and sends no personal data
- ⬜ Google Play listing: screenshots, description, content rating, data safety form
- ⬜ Target SDK and permissions review (only `INTERNET`, plus notification permission on Android 13+)
- ⬜ Test on several devices and Android versions; crash reporting off by default
- ⬜ Turn off cloud backup of app data (`allowBackup=false`); needs manifest support in the packager

### Desktop
- ⬜ Settings window: per-item checkboxes, writing `enabled` back to `config.json` with `json.MarshalIndent`
- ⬜ Settings for alert thresholds, matching Android
- ⬜ Show crypto 24h high and low in the desktop table
- ⬜ Persian UI option; nicer card and typography styling

### Headless service
- ⬜ Hot-reload `config.json` on change, or a documented restart
- ⬜ Health log line per cycle (sources ok / failed)
- ⬜ Optional `-config` flag to choose the config path

### Security (all platforms)
- ⬜ Validate every config value on load (URLs must be https, interval minimum, time formats)
- ⬜ Reject unknown or missing fields where they matter, and report them in the log
- ⬜ Check that the config file is not world-readable on Linux and Windows
- ⬜ Verify downloaded data size and content type before parsing (partly done with body limits)
- ⬜ Publish SHA-256 checksums with each release
- ⬜ Dependency review: `go list -m -u all` and `govulncheck` before each release

### Release process
- ⬜ CI workflow: build and test on every push (GitHub Actions)
- ⬜ Unit tests for parsers (tgju rows, digikalacars JSON, Highcharts block) using saved sample pages
- ⬜ Changelog entries written before tagging, checked by a script

---

## 4. Android security design

Goal: a user cannot change behavior by editing files on the device, and the app holds no secrets.

- **No secrets on the phone.** The phone never holds a bot token or chat ID. Telegram and Bale sending stays on the VPS.
- **Settings in private app storage.** Preferences live in the app sandbox, not in a file a user can open. Done in v0.15.0; values are not encrypted, so a rooted device can read them.
- **Validated input.** Settings are read through typed code with allow-lists: only source and item IDs from `defaultConfig()` are read, and unknown keys are ignored.
- **Signed APK.** Release builds use one keystore, kept outside the repo. Updates must be signed by the same key.
- **Minimal permissions.** `INTERNET`, plus `POST_NOTIFICATIONS` on Android 13+.
- **No cleartext traffic.** All sources are HTTPS; the network security config refuses cleartext.
- **No exported components** unless required.
- **Safe parsing.** Unexpected HTML or JSON fails cleanly; a bad response never overwrites the last good snapshot.
- **No debug logging of settings or responses** in release builds. Release mode is used for the APK since v0.14.2.
- **Rooted devices.** The app cannot fully stop a rooted device from editing its sandbox. The design limits the damage: no secrets are stored there, and the snapshot is display data only.

---

## 5. Decisions to make

1. **Alert scope:** per item only, or also per percent change?
2. **Background refresh:** WorkManager (battery-friendly, OS-chosen times) or exact alarms (with a battery warning)?
3. **Store target:** Google Play only, or also direct APK download from GitHub?
4. **Language:** English only for store v1, or Persian UI from the start?
5. **32-bit devices:** keep arm64 only, or add a separate armv7 APK as a second file?

---

## 6. Keeping this file current

When a release is tagged, in the same commit:
1. Move its finished items into section 1 under the right platform, with `(vX.Y.Z)`.
2. Delete its block from section 2.
3. Add the matching entry to `CHANGELOG.md`.
4. Update the "Current release" line and the tag range in section 1.6.