# Changelog

All notable changes to Dreaminator are documented in this file. The 0.12.0 and 0.12.1 entries describe development iterations included in 0.12.2, not published releases; 0.12.2 supersedes their language synchronization and mandatory EPGImport behavior.

## [0.12.3] - 2026-12-27

### Added
- Receiver switcher in the page header. When the page opens, Dreaminator asks the local network once (UDP broadcast, port 8088) whether other receivers run Dreaminator and links to their own pages. It appears only if one answers. A receiver name can be set in Settings.
- Undo after removing a channel from a list or adding a whole group.
- "Move to top / up / down" in the channel menu, so reordering no longer needs dragging.

### Changed
- Clearer web interface: higher contrast, larger text, watch button on every phone row, labelled "Add" / "In list" buttons, rarely used settings folded under "Advanced", unsaved settings kept while navigating.
- The add-to list picker stays visible while scrolling a group.
- Phones get a tighter layout: a 52 px header, smaller gaps, 44 px controls, a one-line send bar, and channel search behind a magnifier button.

### Fixed
- The header showed the current programme, or "N/A", as if it were the channel.

## [0.12.2] - 2026-12-05

### Changed
- Browser language is local to each browser. A separate TV language setting is saved explicitly; auto follows the receiver's OSD language.
- EPGImport is suggested, not automatically installed or required. Native channel-list EPG still needs a separate EPGImport installation.
- Manual releases require an existing tag at the exact build commit, checked before CI and before publishing.

### Added
- **Detailed non-technical EPG-Importer guide in Web App** (`web/static/app.js`, `web/static/i18n.js`): Expanded the EPG setup card in **Settings** (`open` by default) with 5 clear, color-coded remote steps in all 15 languages, including the Vu+ / openATV path (**Menu → Setup → EPG → EPG-Importer**), manual import (**Yellow**), and daily auto-import.

### Fixed
- Preserve unsaved settings when the browser language changes.
- Returning to the receiver language no longer uses a stale cached summary language.
- Translate UTF-8 byte-string favorite list names correctly on Python 2.7.

- **Localization of common server-generated dates, subscriptions & errors**:
  - Updated `trServer` in `web/static/i18n.js` and `web/static/app.js` to translate subscription expiry dates (`"до 31 декабря 2027"`, `"«Portal» до …"`, `"без срока"`, `"неактивна"`), source reachability checks, stream probe warnings (GStreamer 4097 notice, portal URL errors), and validation/EPG/Picons/TMDB errors.
  - Updated `tr_server` and `_tr_ru_when` in `plugin/Dreaminator/ui_i18n.py` to translate full dates (`"15 ноября в 04:00"`), subscription expiry dates, and `"без срока"` on the Enigma2 TV screen across all 15 languages.

### Packages
- **MIPS (Dreambox DM520 / OpenHDF)**: `dreaminator_0.12.2_all.ipk`
- **ARMv7 (Vu+ Uno 4K SE / openATV)**: `dreaminator_0.12.2_vuuno4kse.ipk`

## [0.12.1] - Development snapshot, 2026-11-17

### Changed
- **English `opkg` installer & package metadata**: Translated the `postinst` shell output and IPK `control` description in `tools/mkipk/main.go` to English (`Dreaminator installed. Open in your browser: ...`).

### Added
- **Automatic EPGImport dependency**: Added `Depends: enigma2-plugin-extensions-epgimport` to the IPK `control` metadata in `tools/mkipk/main.go` (and verified in `tools/check_packages.py`) so `opkg` automatically installs `enigma2-plugin-extensions-epgimport` alongside Dreaminator.

### Packages
- **MIPS (Dreambox DM520 / OpenHDF)**: `dreaminator_0.12.1_all.ipk`
- **ARMv7 (Vu+ Uno 4K SE / openATV)**: `dreaminator_0.12.1_vuuno4kse.ipk`

## [0.12.0] - Development snapshot, 2026-11-17

### Added
- **Multi-language Web App (15 languages)**: Full localization of all views (Channels, Lists/Bouquets, Receiver Bouquets, Sources, Settings, modals, toasts, and EPG/Picon/TMDB status messages) in `web/static/i18n.js`, `web/static/app.js`, `web/static/receiver.js`, `web/static/index.html`, and `tools/fakebox/tv.html`:
  - Portuguese (`pt`), French (`fr`), Hebrew (`he`), Arabic (`ar`), Italian (`it`), German (`de`), Spanish (`es`), Polish (`pl`), English (`en`), Japanese (`ja`), Chinese (`zh`), Thai (`th`), Turkish (`tr`), Czech (`cs`), and Russian (`ru`).
- **Automatic browser language detection**: Defaults to `"auto"` using `navigator.languages` / `navigator.language`, listens for live `languagechange` events, and includes a quick language selector in the top bar and Settings.
- **Right-to-Left (RTL) layout support**: Automatic `dir="rtl"` document switching and RTL CSS rules in `web/static/style.css` for Hebrew (`he`) and Arabic (`ar`).
- **Language-aware pluralization & date formatting**: Locale-specific plural rules and date/time formatting across all 15 supported languages.
- **Web-to-TV language synchronization**:
  - Added `Settings.Language`, `NormalizeLanguage`, `SetLanguage`, and `Summary.Language` in the Go backend (`internal/app/state.go`, `internal/app/bouquets.go`, `internal/app/info.go`).
  - Added `POST /api/language` endpoint (`internal/server/server.go`) so selecting or auto-detecting a language in the Web App updates the Enigma2 TV UI automatically.
- **Multi-language Enigma2 TV UI (Python 2.7 & Python 3)**:
  - Added `plugin/Dreaminator/ui_i18n.py` with translations, duration/day/date formatters, and server-message localization across all 15 languages.
  - Wired `ui_i18n` across `plugin.py`, `ui_shell.py`, `ui_detail.py`, `ui_search.py`, `ui_guide.py`, `ui_widgets.py`, `ui_dialogs.py`, `ui_library.py`, `ui_bouquet.py`, `ui_epgkey.py`, `ui_api.py`, and `plugin/DreaminatorEPG/plugin.py`.
  - Dynamic skin rebuilding before `Screen.__init__` so screen labels adapt to the active language, plus automatic Latin keyboard initialization (`en` layout) in `ui_models.py` / `ui_search.py` for non-Russian languages.
- **Tests**:
  - Added `web/i18n.test.mjs` validating all 15 dictionaries, placeholder parity, browser language detection, RTL detection, and `receiverUI` localization.
  - Added `TestLanguageSettings` (`internal/app/info_test.go`) and `TestLanguageEndpoint` (`internal/server/receiver_test.go`).
  - Added `I18nTests` in `tools/plugin-harness/test_shell.py` covering dictionary completeness, format specifiers, helper formatting, and HD/Full-HD skin bounds (`check_bounds`) in translated screens.

### Changed
- `internal/app/bouquets.go`: `UpdateSettings` preserves an existing `Language` when omitted and clears it back to auto-detection when `"auto"` is sent.
- `web/responsive.test.mjs`: Pinned fixture language to `ru` so existing responsive layout assertions remain deterministic regardless of host browser locale.

### Packages
- **MIPS (Dreambox DM520 / OpenHDF)**: `dreaminator_0.12.0_all.ipk`
- **ARMv7 (Vu+ Uno 4K SE / openATV)**: `dreaminator_0.12.0_vuuno4kse.ipk`

## [0.11.2] - 2026-10-29

### Added
- Native TV catalog with live channels, movies/series from Stalker portals, search, favorites, recents, and optional TMDB metadata.
- Daily programme guide, M3U catch-up, channel-list archive menu entry, and optional EPG-key integration.
- Separate MIPS (`_all.ipk`) and ARMv7 (`_vuuno4kse.ipk`) packages with automated CI/CD, QEMU smoke tests, and SHA-256 checksums.
