# Changelog

All notable changes to this project are documented here.
Format follows Keep a Changelog; versions follow Semantic Versioning.

## [0.12.3] - 2026-11-27
### Changed
- `-version` flag (with `-v` alias) prints version, commit and build time

## [0.12.2] - 2026-11-27
### Added
- `skip_days` config option to suppress all scheduled messages on chosen weekdays
- `active_hours` config option: messages are sent only within a daily time window, for all recipients

## [0.12.1] - 2026-11-24
### Fixed
- Add publish script plus some few changes.

## [0.12.0] - 2026-11-23
### Fixed
- Some few file changes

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
- A successfully delivered Telegram message with an unreadable response is no longer reported as a failure
- A failed car chunk no longer stops the remaining chunks
- Car messages retry on transient connection errors and pause between parts

## [0.10.0] - 2026-11-22
### Added
- Daily car price list from the digikalacars catalog API, cheapest first, sent at configured times
- `cars` config block and per-recipient `cars` flag
### Fixed
- Scheduled messages use the configured time zone (time/tzdata embedded)

## [0.9.0] - 2026-11-18
### Changed
- Price messages are sent on clock-aligned slots per recipient (for example 60 minutes at 08:00, 09:00, 10:00)
- Fetching from tgju and sending to Telegram are separate: data is fetched on `interval_minutes`, and the latest snapshot is sent on each recipient's slot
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
- Chart retries on Telegram upload errors, with a delivery-based interval
- Chart rendering with price and date axis labels (uses golang.org/x/image)
### Changed
- Chart interval is set only after a successful delivery

## [0.4.0]
### Added
- Multiple Telegram recipients with per-recipient `interval_minutes`
- 24h low and high for crypto items
- Crypto coins ZEC and XMR
- Retry on HTTP 5xx responses from source pages
### Changed
- Telegram config uses `recipients` instead of `chat_id`
- Notification text shortened to a single line

## [0.3.0]
### Added
- Fyne desktop window with sections, English labels, Latin digits
- Per-item icons: flags, gold and coin vectors, crypto circles
- Refresh button with busy state and cooldown
- System tray with Show/Refresh/Quit, hide on close
- Windows notifications on value change
### Changed
- Layout switched from RTL attempt to English LTR

## [0.2.0]
### Added
- Telegram message formatter and sender
- Message footer with update and next-run times
- Headless loop with systemd-ready shutdown on SIGTERM
- File logging with `debug` and `log.enabled` as independent switches

## [0.1.0]
### Added
- Fetch source pages in memory and parse rows by `data-market-nameslug`
- Persian and Latin digit normalization
- Currency, gold, silver, coin and crypto sources from config
- Debug logging per step