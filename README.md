# Hemati ASCII Screensaver

```text
   ▄█    █▄       ▄████████   ▄▄▄▄███▄▄▄▄      ▄████████     ███      ▄█
  ███    ███     ███    ███ ▄██▀▀▀███▀▀▀██▄   ███    ███ ▀█████████▄ ███
  ███    ███     ███    █▀  ███   ███   ███   ███    ███    ▀███▀▀██ ███▌
 ▄███▄▄▄▄███▄▄  ▄███▄▄▄     ███   ███   ███   ███    ███     ███   ▀ ███▌
▀▀███▀▀▀▀███▀  ▀▀███▀▀▀     ███   ███   ███ ▀███████████     ███     ███▌
  ███    ███     ███    █▄  ███   ███   ███   ███    ███     ███     ███
  ███    ███     ███    ███ ███   ███   ███   ███    ███     ███     ███
  ███    █▀      ██████████  ▀█   ███   █▀    ███    █▀     ▄████▀   █▀
```

The custom **Hemati** Unicode block screensaver built for **Omarchy Linux** and ported to a native, zero-dependency **Windows 10/11 (`.scr`)** screensaver and standalone **Linux TrueColor terminal** binary.

## Features

- **14 animated effects** (cycling randomly or pinned individually):
  `beams`, `matrix`, `decrypt`, `rain`, `fireworks`, `waves`, `burn`, `slide`, `wipe`, `blackhole`, `spotlights`, `scattered`, `synthgrid`, and `rings`.
- **5 built-in color themes:**
  - `hackerman` — Default Omarchy Hackerman palette (`#0B0C16` background with `#82FB9C` → `#7CF8F7` → `#829DD4`)
  - `classic` — Omarchy / `ttfx` per-effect palettes on pure black
  - `oled-hackerman` — Pure `#000000` OLED background with Hackerman accents
  - `amber` — Warm amber CRT phosphor
  - `monochrome` — Crisp ice-white monochrome
- **Windows native `.scr`:**
  - Single self-contained 64-bit binary (no Python, runtime, or Nerd Fonts needed).
  - Pixel-exact Unicode block rendering (seamless blocks, Per-Monitor HiDPI aware).
  - Multi-monitor support (centers `HEMATI` independently on every display).
  - Native Windows Screen Saver Settings live preview (`/p`) and Settings dialog (`/c`).
- **Linux support:**
  - **Omarchy Linux:** Installs [screensaver.txt](screensaver.txt) into `~/.config/omarchy/branding/screensaver.txt` for `omarchy-launch-screensaver` (`ttfx`).
  - **Any Linux terminal:** Standalone 24-bit TrueColor CLI binary with live resize handling (`Space` skips to the next effect, any other key exits).

---

## Install on Windows

Download **`Hemati-Screensaver-Windows.zip`** from the [Latest Release](https://github.com/dcoffline/hemati-screensaver/releases/latest) and extract it:

### Option 1 — One-Click Installer (Recommended)
1. Double-click `Install-Hemati-Screensaver.bat`.
2. Approve the Administrator prompt (copies `Hemati.scr` into `C:\Windows\System32\Hemati.scr`, unblocks it, and sets it as your active screensaver).
3. Windows **Screen Saver Settings** opens automatically — click **Settings...** to pick your theme, effect, or speed, or **Preview** to test.

### Option 2 — Manual Install
- Right-click `Hemati.scr` → **Install** (or **Test** to preview fullscreen).
- To remove later, run `Uninstall-Hemati-Screensaver.bat` or delete `C:\Windows\System32\Hemati.scr`.

### Windows CLI Flags
| Flag | Action |
| :--- | :--- |
| `/s` | Run fullscreen across all monitors |
| `/c` | Open the native Settings dialog |
| `/p <HWND>` | Preview inside a parent window (used by Windows Settings) |
| `/w` | Windowed 1280×720 preview (`Space` = next effect, `Esc` = quit) |

---

## Install on Linux

### Option 1 — Omarchy Desktop (Native Wayland `omarchy-launch-screensaver`)
```bash
git clone https://github.com/dcoffline/hemati-screensaver.git
cd hemati-screensaver
./linux/install-omarchy.sh --test
```
This backs up any existing `~/.config/omarchy/branding/screensaver.txt`, installs the Hemati wordmark, and launches `omarchy-launch-screensaver force`.

### Option 2 — Standalone Linux Terminal Screensaver (Any Distro)
Download `Hemati-Screensaver-Linux-amd64.tar.gz` from [Releases](https://github.com/dcoffline/hemati-screensaver/releases/latest) or build from source:
```bash
go build -o hemati-screensaver .
./hemati-screensaver
```
Useful flags:
```bash
./hemati-screensaver --effect beams --theme hackerman --speed 1.0 --label
./hemati-screensaver --list-effects
./hemati-screensaver --list-themes
./hemati-screensaver --input /path/to/custom.txt
```
Press `Space` to jump to the next effect, or any other key to exit.

---

## Customizing the ASCII Art

The Hemati wordmark is embedded directly in both binaries via `//go:embed screensaver.txt`. To swap the art without rebuilding on Windows, drop a UTF-8 `screensaver.txt` file in the same folder as `Hemati.scr`.

---

## Building From Source

Requires Go 1.22+ (zero external Go dependencies, pure standard library):

```bash
make test          # Run unit tests across all 14 effects & resolutions
make build-windows # Cross-compile dist/Hemati.scr (Win64 GUI PE32+)
make build-linux   # Compile dist/hemati-screensaver (Linux x64)
make package       # Build Windows .zip and Linux .tar.gz release bundles
```

## License

[MIT](LICENSE)
