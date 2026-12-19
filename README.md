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

The custom **Hemati** Unicode block screensaver originally built for **Omarchy Linux**, ported natively across **Windows**, **macOS**, **Chromebook (ChromeOS)**, and **Linux**.

## Features

- **14 animated effects** (cycling randomly or pinned individually):
  `beams`, `matrix`, `decrypt`, `rain`, `fireworks`, `waves`, `burn`, `slide`, `wipe`, `blackhole`, `spotlights`, `scattered`, `synthgrid`, and `rings`.
- **5 built-in color themes:**
  - `hackerman` — Default Omarchy Hackerman palette (`#0B0C16` background with `#82FB9C` → `#7CF8F7` → `#829DD4`)
  - `classic` — Omarchy / `ttfx` per-effect palettes on pure black
  - `oled-hackerman` — Pure `#000000` OLED background with Hackerman accents
  - `amber` — Warm amber CRT phosphor
  - `monochrome` — Crisp ice-white monochrome
- **Pixel-exact block rendering:** Seamless `█ ▀ ▄ ▌` glyphs on HiDPI / Retina displays with zero font seams and zero external runtime dependencies.

## Platform Matrix

| Platform | Package ([Latest Release](https://github.com/dcoffline/hemati-screensaver/releases/latest)) | Integration |
| :--- | :--- | :--- |
| **Windows 10/11 (x64)** | `Hemati-Screensaver-Windows.zip` | Native `Hemati.scr` (multi-monitor, `/p` preview, `/c` Settings dialog) + 1-click installer |
| **macOS (Apple Silicon & Intel)** | `Hemati-Screensaver-macOS.zip` | Native universal `Hemati.saver` (`ScreenSaverView` + System Settings Options sheet) + universal terminal CLI |
| **Chromebook (ChromeOS)** | `Hemati-Screensaver-Chromebook.zip` | Manifest V3 auto-idle Chrome Extension (`chrome.idle` + `chrome.power`) + offline installable PWA ([Live Web App](https://dcoffline.github.io/hemati-screensaver/)) |
| **Linux (Omarchy & Any Distro)** | `Hemati-Screensaver-Linux-amd64.tar.gz` / `arm64` | Omarchy Wayland branding installer + standalone 24-bit TrueColor terminal CLI |

---

## Install on Windows

Download **`Hemati-Screensaver-Windows.zip`** from the [Latest Release](https://github.com/dcoffline/hemati-screensaver/releases/latest) and extract it:

1. **One-Click Installer:** Double-click `Install-Hemati-Screensaver.bat` and approve the Administrator prompt. It unblocks `Hemati.scr`, copies it to `C:\Windows\System32\Hemati.scr`, sets it active, and opens Windows **Screen Saver Settings**.
2. **Manual:** Right-click `Hemati.scr` → **Install** (or **Test**).
3. **Uninstall:** Double-click `Uninstall-Hemati-Screensaver.bat`.

Windows flags: `/s` fullscreen · `/c` Settings dialog · `/p <HWND>` preview · `/w` windowed test (`Space` = next effect, `Esc` = quit).

---

## Install on macOS

Download **`Hemati-Screensaver-macOS.zip`** from the [Latest Release](https://github.com/dcoffline/hemati-screensaver/releases/latest) (universal Apple Silicon + Intel `Hemati.saver` + CLI), extract it, and run:

```bash
cd ~/Downloads/Hemati-Screensaver-macOS
./install-macos.sh
```

This removes the download quarantine attribute, copies `Hemati.saver` into `~/Library/Screen Savers/`, refreshes macOS's screensaver cache, and opens **System Settings → Screen Saver**. Click **Options...** to pick your effect, color theme, or speed.

- **Build locally on a Mac from source:** `git clone https://github.com/dcoffline/hemati-screensaver.git && cd hemati-screensaver && ./macos/install-macos.sh` (requires Xcode Command Line Tools: `xcode-select --install`).
- **Terminal CLI (macOS):** `./hemati-screensaver` (included in the macOS release zip).
- **Uninstall:** `./uninstall-macos.sh`

---

## Install on Chromebook (ChromeOS)

ChromeOS does not support native OS screensaver plugins, so two seamless options are included:

### Option 1 — Auto-Launching ChromeOS Extension (Recommended)
Automatically launches the fullscreen Hemati screensaver whenever your Chromebook sits idle, and dismisses cleanly on any keypress or mouse move:

1. Download and extract **`Hemati-Screensaver-Chromebook.zip`** from the [Latest Release](https://github.com/dcoffline/hemati-screensaver/releases/latest) into a permanent folder (e.g., `My files / Hemati`).
2. Open `chrome://extensions` in Chrome and toggle **Developer mode** ON.
3. Click **Load unpacked** and choose the `extension` folder.
4. Click the green **H** icon in your toolbar to configure the idle timeout (`1`–`15` min), effect, and theme, or click **Launch Fullscreen**.

### Option 2 — Installable Offline Web App (PWA)
Open **[https://dcoffline.github.io/hemati-screensaver/](https://dcoffline.github.io/hemati-screensaver/)** in Chrome and click **Install** in the address bar (or open `pwa/index.html` offline from the Chromebook zip). Press `F` (or the Chromebook Fullscreen key `⤢`) for fullscreen, `Space` for next effect, and `S` for settings.

### Option 3 — Chromebook Linux (Crostini)
If Linux is enabled on your Chromebook, grab `Hemati-Screensaver-Linux-amd64.tar.gz` (Intel/AMD) or `Hemati-Screensaver-Linux-arm64.tar.gz` (ARM) and run `./hemati-screensaver`.

---

## Install on Linux

### Option 1 — Omarchy Desktop (`omarchy-launch-screensaver`)
```bash
git clone https://github.com/dcoffline/hemati-screensaver.git
cd hemati-screensaver
./linux/install-omarchy.sh --test
```

### Option 2 — Standalone Linux Terminal Screensaver
Download `Hemati-Screensaver-Linux-amd64.tar.gz` (or `arm64`) from [Releases](https://github.com/dcoffline/hemati-screensaver/releases/latest) or run:
```bash
go build -o hemati-screensaver .
./hemati-screensaver --effect random --theme hackerman
```
Press `Space` for next effect, or any other key to exit.

---

## Customizing the ASCII Art

- **Windows:** Place a UTF-8 `screensaver.txt` beside `Hemati.scr`.
- **macOS:** Place a UTF-8 `screensaver.txt` at `~/Library/Application Support/HematiScreensaver/screensaver.txt`.
- **Linux CLI:** Run `./hemati-screensaver --input /path/to/screensaver.txt`.

## Building From Source

```bash
make test          # Run Go unit tests across all 14 effects & resolutions
make package       # Build Windows, Linux (amd64 + arm64), and Chromebook bundles
./macos/build-saver.sh # On macOS: build universal Hemati.saver bundle
```

## License

[MIT](LICENSE)
