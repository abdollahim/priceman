# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versions follow [Semantic Versioning](https://semver.org/).

## [0.16.7] - 2026-12-17
### Fixed
- Digit grouping is applied everywhere: chart axis labels and captions, car discount line, Android crypto USD values
- Percentages use one formatter with an explicit sign

## [0.16.6] - 2026-12-16
### Added
- Each recipient has a `name`, shown in logs with its chat ID

## [0.16.5] - 2026-12-15
### Changed
- Price sources, charts and cars are fetched one at a time with a random pause between them (`fetch_pacing`), instead of a burst at each interval
- Snapshot is stored only after the whole cycle completes

## [0.16.4] - 2026-12-06
### Changed
- Desktop app ID is `com.priceman.desktop`; notifications, tray menu and window text use Priceman
- Example config log path uses `/var/log/priceman`
### Removed
- Old local release scripts (replaced by `scripts/publish.ps1`)

## [0.16.3] - 2026-12-06
### Changed
- Product renamed to Priceman: repository, Go module, binary names, window titles, About text and version output
- Release assets are named `priceman-desktop-<version>.exe`, `priceman-headless-<version>-linux-amd64` and `priceman-android-<version>-arm64.apk`
- Older releases keep their `pricewatch-*` asset names

## [0.16.2] - 2026-12-06
### Changed
- Release notes include the changelog section for that version, the commit and build time, SHA-256 checksums of each file, and a compare link to the previous release
- `publish.ps1 -NotesOnly` rewrites the notes of existing releases without rebuilding or uploading files

## [0.16.1] - 2026-12-06
### Fixed
- Network timeouts and dropped connections are retried, not only HTTP 5xx
- A failed fetch keeps the last good value (marked "stale") instead of showing "unavailable"
- Status line names the sources that failed in the last fetch

## [0.16.0] - 2026-12-05
### Added
- Android app shows the stored snapshot on open, with the last-updated time and its age
- Fetch on open only when the snapshot is older than the chosen interval (10, 30 or 60 minutes)
- Refresh interval setting in Settings; reset restores the default
- Manual Refresh allowed once every 3 minutes, with a countdown on the button
### Changed
- Settings and the list follow the selected items; deselected items are never shown, even if stored
### Fixed
- Stored snapshot is validated against the known sources and items; unknown or malformed entries are ignored

## [0.15.0] - 2026-12-05
### Added
- Android settings: check or uncheck each source and each item; choices are stored in the app's private preferences
- Reset to defaults in settings
- About text in settings shows version, commit and build time
### Changed
- Android refresh fetches only the selected sources and items
### Fixed
- Android version metadata now works. Version 0.14.1 listed it as delivered, but the About text showed `dev` until this release

## [0.14.2] - 2026-12-04
### Changed
- Android APK is built for arm64 only and in release mode; download size reduced from about 117 MB to about 30 MB
- Build and publish scripts name the APK with the `-arm64` suffix, and publish attaches it
- Note: the APK does not support 32-bit-only Android devices

## [0.14.1] - 2026-12-04
### Changed
- Android value column wraps instead of running off the screen
- Desktop window title shows version, commit and build time
- Android build carries version, commit and build time metadata

## [0.14.0] - 2026-12-04
### Added
- Android app shows every item from the currency, gold, coin and crypto sources, grouped by section with Persian titles
- Items that fail to load appear as "unavailable" instead of being hidden
- Crypto rows show USD and rial values
### Changed
- Android list uses a two-column row layout (name left, value right)

## [0.13.0] - 2026-11-25
### Added
- Android app (Fyne): price list, refresh on demand
- Release assets include the Android `.apk` when the NDK is configured at publish time

## [0.12.3] - 2026-11-27
### Changed
- `-version` flag (with `-v` alias) prints version, commit and build time

## [0.12.2] - 2026-11-27
### Added
- `skip_days` config option to suppress all scheduled messages on chosen weekdays
- `active_hours` config option: messages are sent only within a daily time window, for all recipients

## [0.12.1] - 2026-11-24
### Changed
- Publish script and release process updates

## [0.12.0] - 2026-11-23
### Changed
- Release tagging and GitHub release workflow

## [0.11.1] - 2026-11-23
### Added
- Car list sent in numbered messages of 10, numbering continues across messages
### Fixed
- Telegram "message is too long" errors for large car lists
- Accepted Telegram responses with unreadable bodies are no longer reported as failures
- A failed car part no longer stops the remaining parts
- Car messages retry on transient connection errors

## [0.11.0] - 2026-11-23
### Changed
- Prices, charts and cars are fetched together in one cycle on `interval_minutes`, and logged as one snapshot
- Scheduled chart and car messages are sent from the latest snapshot and never trigger a fetch
- A failed source keeps its previous data in the snapshot
### Fixed
- Long car lists are split into messages of 10 cars, numbered continuously, to stay under Telegram's length limit
- Car messages retry on transient connection errors and pause between parts

## [0.10.0] - 2026-11-22
### Added
- Daily car price list from the digikalacars catalog API, cheapest first, sent at configured times
- `cars` config block and per-recipient `cars` flag
### Fixed
- Scheduled messages use the configured time zone (time/tzdata embedded)

## [0.9.0] - 2026-11-18
### Changed
- Price messages are sent on clock-aligned slots per recipient (for example 08:00, 09:00, 10:00)
- Fetching and sending are separate: data is fetched on `interval_minutes`, and the latest snapshot is sent on each recipient's slot
### Fixed
- Price messages no longer drift from the startup time (for example 07:04, 08:04)

## [0.8.0] - 2026-11-18
### Changed
- Charts are sent on a fixed daily schedule (`chart_schedule.times`) instead of per-chart intervals
- `interval_hours` removed from chart config

## [0.7.0] - 2026-11-18
### Added
- Gold 18k performance charts (6 months, 3 months, 1 month, 2 weeks) as a 2x2 grid
- `group_title` for chart groups, shown as a header on the grid image

## [0.6.0] - 2026-11-18
### Added
- Charts combined into a 2x2 grid image per group, with one caption per panel
- `group` field for chart config

## [0.5.0] - 2026-11-18
### Added
- Performance charts for BTC (6 months, 3 months, 1 month, 2 weeks), sent to Telegram as photos
- Per-recipient `charts` flag to enable or disable chart delivery
- Chart retries on Telegram upload errors
- Chart rendering with price and date axis labels
### Changed
- Chart interval is set only after a successful delivery

## [0.4.0] - 2026-11-18
### Added
- Multiple Telegram recipients with per-recipient `interval_minutes`
- 24h low and high for crypto items
- Crypto coins ZEC and XMR
- Retry on HTTP 5xx responses from source pages
### Changed
- Telegram config uses `recipients` instead of `chat_id`
- Notification text shortened to a single line

## [0.3.0] - 2026-11-18
### Added
- Fyne desktop window with sections, English labels and Latin digits
- Per-item icons: flags, gold and coin vectors, crypto circles
- Refresh button with busy state and cooldown
- System tray with Show, Refresh and Quit; hide on close
- Windows notifications on value change
### Changed
- Layout switched from an RTL attempt to English LTR

## [0.2.0] - 2026-11-18
### Added
- Telegram message formatter and sender
- Message footer with update and next-run times
- Headless loop with clean shutdown on SIGTERM
- File logging, with `debug` and `log.enabled` as independent switches

## [0.1.0] - 2026-11-18
### Added
- Fetch source pages in memory and parse rows by `data-market-nameslug`
- Persian and Latin digit normalization
- Currency, gold, silver, coin and crypto sources from config
- Debug logging per step