# MyTieZ

[简体中文](./README.md) | English

A lightweight desktop clipboard manager built with Go and the native UI framework [MyGo](https://github.com/egoist/mygo), with UI design and core interactions inspired by [tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard).

## Download

- **Windows Installer (x64, v0.2.0)**: [mytiez-setup-0.2.0-amd64.exe](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-setup-0.2.0-amd64.exe)
- **Windows Portable (x64, v0.2.0)**: [mytiez-portable-0.2.0-amd64.zip](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-portable-0.2.0-amd64.zip)
- **macOS Installer (arm64, v0.2.0)**: [mytiez-0.2.0-arm64.dmg](https://github.com/llxo/MyTieZ/releases/download/v0.2.0/mytiez-0.2.0-arm64.dmg)
- **All Releases**: [GitHub Releases](https://github.com/llxo/MyTieZ/releases/latest)

## Screenshots

<table>
  <tr>
    <th width="25%">Main Panel (Light)</th>
    <th width="25%">Main Panel (Dark)</th>
    <th width="25%">Category Filter</th>
    <th width="25%">Appearance Settings</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/main-light.webp" alt="Main Panel Light" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/main-dark.webp" alt="Main Panel Dark" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/filter-images.webp" alt="Category Filter" width="200" /></td>
    <td align="center"><img src="./docs/screenshots/settings.webp" alt="Appearance Settings" width="200" /></td>
  </tr>
</table>

<details>
<summary>More Screenshots: Wide Dual-Pane, Multi-Select Sequential Paste & Wide Settings</summary>
<br />
<table>
  <tr>
    <th width="50%">Wide Dual-Pane Preview (Light)</th>
    <th width="50%">Wide Dual-Pane Preview (Dark)</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/wide-preview-light.webp" alt="Wide Dual-Pane Preview Light" width="420" /></td>
    <td align="center"><img src="./docs/screenshots/wide-preview-dark.webp" alt="Wide Dual-Pane Preview Dark" width="420" /></td>
  </tr>
</table>
<table>
  <tr>
    <th width="34%">Multi-Select & Queue Paste</th>
    <th width="66%">Wide Settings Navigation</th>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/multi-select-zoom.webp" alt="Multi-Select and Queue Paste" width="240" /></td>
    <td align="center"><img src="./docs/screenshots/wide-settings.webp" alt="Wide Settings Navigation" width="460" /></td>
  </tr>
</table>
</details>

## Features

### Capture, Organization & Search
- **All-Format Capture**: Automatically records plain text, rich text (HTML), links, code snippets, images, and file lists with source app icon/process detection, deduplication, and configurable history limits (`200` / `500` / `1000` / `Unlimited`).
- **Categories, Sorting & Tags**: Filter across 6 content types, sort by Recent Activity / First Copied / Last Used / Usage Count, pin important items, and organize with custom `#tags`.
- **Pinyin & No-Focus Search**: Instant keyword and Chinese Pinyin search; even in No-Focus mode, you can type directly to filter and navigate items with arrow keys.

### Quick Activation & Paste Workflow
- **Flexible Window Behavior**: Override `Win+V` or bind custom global hotkeys, with cursor-following placement, screen-edge auto-docking, hide on blur, window pinning, and No-Focus mode.
- **Versatile Pasting**: Quick-paste via number hotkeys (`Alt+1~9`, etc.), global plain-text paste shortcut, and selectable paste strategies (Auto by target app / `Shift+Insert` / `Ctrl+V` / Game Mode keystroke typing).
- **Multi-Select & Sequential Paste Queue**: Select multiple items to merge-copy, batch-delete, or paste one by one in order; enable Sequential Paste Mode to automatically queue newly copied items.
- **Drag-Out & Content Editing**: Drag images, files, text, or links directly out to external apps; edit text inline or open text/code in an external editor with automatic file-change sync back to history.
- **Card Context Menu**: Tailored right-click actions by item type—common actions include editing tags, quick-tag submenu toggling, pin/unpin, multi-select, and delete; plus open/show in folder & copy paths for files, pin sticker & save image for images, inline edit for text/code, and paste as plain text for rich text.

### Wide Preview & Desktop Image Stickers
- **Wide Dual-Pane Layout**: Widen the window to automatically reveal a resizable split preview pane with full-size image viewing, partial text selection copy/paste, and quick actions.
- **Desktop Image Stickers**: Pin any image item as an always-on-top floating sticker window with wheel zoom (`10%–800%`), `Ctrl+Wheel` opacity control, 90° clockwise rotation, horizontal flip, double-click to close, and quick copy/save.

### Privacy Protection & Copy Rules
- **Sensitive Content Masking**: Built-in detection for phone numbers, ID cards, emails, URLs, secrets/tokens, and passwords plus custom regex rules, auto-tagging `#sensitive` with configurable masking preview; sensitive records are encrypted via DPAPI on Windows.
- **App Blacklist & Text Cleanup**: Ignore specific source apps (with one-click presets for common password managers) or apply per-app/global regex replacement rules before saving (e.g., stripping URL tracking parameters).
- **Local SQLite & Encrypted Backup**: Stores history locally in SQLite (supports `--portable` or adjacent `data/` folder), with full ZIP export/import backup and optional AES-256 password encryption.

### Appearance & Daily Experience
- **Themes & Customization**: 10 built-in theme presets (Default, Mica, Acrylic, Sakura, Aurora, Cyberpunk, Gold, Monochrome, Matcha, Terminal), JSON theme import/export, Light / Dark / System modes, custom accent colors with a color picker, vector UI scaling, and font selection.
- **Layout & System Integration**: Compact card mode, hover-to-show card actions, per-type default open-with apps, system tray, Simplified Chinese / Traditional Chinese / English localization, and in-app auto-updates.

## Platform Support

- **Windows (Primary)**: Full support for clipboard watching, auto-paste, `Win+V` override, source app detection, system tray, and auto-update.
- **macOS (Experimental)**: Core features are available (including clipboard watching/writing, auto-paste, source app detection, search, tags, tray, and auto-update), with a few platform edge cases remaining (for example, global shortcuts cannot open the panel while a password input field has focus due to macOS Secure Input). **Note: macOS builds have not been rigorously tested, and installers are not signed or notarized with an Apple Developer ID.** After opening the `.dmg` and dragging `MyTieZ.app` to `Applications`, if macOS reports the app as damaged or from an unidentified developer, run the following command in Terminal before opening it:

  ```bash
  xattr -cr /Applications/MyTieZ.app
  ```

## Development & Testing

Requires Go `1.27+` (the [MyGo CLI](https://github.com/egoist/mygo) version is pinned via `go.mod`, no global installation needed):

```powershell
# Run in development mode
go tool mygo dev

# Regenerate i18n catalog after editing locales/*.json
go tool mygo generate

# Run unit tests
go test -count=1 ./internal/...

# Run static checks
go tool mygo vet .

# Build release package
go tool mygo build
```

## Project Structure

```text
├── main.go              # Application entry point and embedded assets
├── mygo.json            # MyGo app and i18n configuration
├── locales/             # Simplified Chinese / Traditional Chinese / English locales
└── internal/
    ├── app/             # Main panel, settings view, interactions, and caches
    ├── store/           # Local SQLite storage, search, privacy masking, and encryption
    └── sys/             # Platform-native system bridges
```

## Acknowledgements

- UI design and interaction inspiration come from [jimuzhe/tiez-clipboard](https://github.com/jimuzhe/tiez-clipboard); thanks to the original author for the great design.
- Thanks to [egoist/mygo](https://github.com/egoist/mygo) for the Go native desktop UI and system integration framework.

## License

[GPL-3.0](./LICENSE)
