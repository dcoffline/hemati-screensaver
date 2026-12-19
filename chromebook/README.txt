Hemati ASCII Screensaver for Chromebook (ChromeOS)
==================================================

ChromeOS does not support third-party native OS screensaver plugins (.scr/.saver),
so this package includes BOTH an auto-launching Manifest V3 Chrome Extension AND
an offline-capable fullscreen Web App / PWA.

Option 1 — Auto-Launching ChromeOS Extension (Recommended)
----------------------------------------------------------
Automatically launches the fullscreen Hemati screensaver whenever your
Chromebook goes idle (and dismisses on any keypress or mouse movement):

  1. Extract this zip folder somewhere permanent (e.g. "My files / Hemati").
  2. Open Chrome and go to:  chrome://extensions
  3. Toggle ON "Developer mode" (top right).
  4. Click "Load unpacked" and select the `extension` folder inside this package.
  5. Pin the green "H" icon in your Chrome toolbar and click it to:
     - Set your idle auto-launch timer (1 / 2 / 5 / 10 / 15 min, or Off)
     - Pick any of the 14 effects & 5 color themes (Hackerman default)
     - Click "Launch Fullscreen" anytime

Option 2 — Offline Fullscreen Web App / PWA (No Extension Needed)
-----------------------------------------------------------------
  - Online / Installable PWA:
      Open https://dcoffline.github.io/hemati-screensaver/ in Chrome and click
      the Install icon in the address bar (or Menu -> Cast, save, and share ->
      Install page as app). Works completely offline once installed!
  - Local offline file:
      Open `pwa/index.html` directly in Chrome and press the Chromebook
      Fullscreen key (F4 / ⤢) or press `F`.

Keyboard Shortcuts (Interactive Mode)
-------------------------------------
  F       Toggle Fullscreen
  Space   Jump to next effect
  S       Show / hide settings bar
  Double-click canvas to toggle Fullscreen

Option 3 — Chromebook Linux (Crostini)
--------------------------------------
If you have Linux enabled on your Chromebook, you can also download
`Hemati-Screensaver-Linux-amd64.tar.gz` (Intel/AMD Chromebook) or
`Hemati-Screensaver-Linux-arm64.tar.gz` (ARM Chromebook) from GitHub Releases
and run `./hemati-screensaver` directly in your Linux terminal!
