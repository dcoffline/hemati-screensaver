Hemati ASCII Screensaver for Windows (64-bit)
=============================================

A native Windows (.scr) port of your Omarchy Hemati ASCII screensaver.

Features
--------
- Self-contained native Windows 64-bit screensaver (Hemati.scr) — no runtime,
  Python, terminal, or special fonts required.
- Pixel-exact Unicode block rendering (zero font seams, Per-Monitor HiDPI aware).
- Multi-monitor support (centers HEMATI independently on every display).
- 14 Omarchy / terminaltexteffects-inspired animations cycling randomly:
  Beams, Matrix, Decrypt, Rain, Fireworks, Waves, Burn, Slide, Wipe,
  Blackhole, Spotlights, Scattered, Synthgrid, and Rings.
- Built-in Windows Settings dialog ("Settings..." in Screen Saver Settings)
  with 5 color themes (Hackerman default, Omarchy Classic per-effect colors,
  OLED Black + Hackerman, Amber Phosphor, Monochrome Ice), speed control,
  and single-effect pinning.
- Native live preview inside Windows Screen Saver Settings.

How to Install on Windows
-------------------------
Option 1 (Recommended — One Click):
  1. Extract this zip folder.
  2. Double-click "Install-Hemati-Screensaver.bat".
  3. Approve the Administrator prompt (copies Hemati.scr into C:\Windows\System32).
  4. Windows Screen Saver Settings will open automatically with Hemati selected!
     Click "Settings..." to customize theme/effect/speed, or "Preview" to test.

Option 2 (No Installer Script):
  1. Extract Hemati.scr.
  2. Right-click Hemati.scr -> "Install" (or copy it to C:\Windows\System32\).
  Note: If Windows SmartScreen warns about an unsigned file, click
  "More info" -> "Run anyway" (or right-click Hemati.scr -> Properties ->
  check "Unblock" -> OK).

Testing & Shortcuts
-------------------
- Double-click Hemati.scr (or run `Hemati.scr /s`) to preview fullscreen.
- Run `Hemati.scr /w` in a terminal for a 1280x720 window (Space = next effect, Esc = quit).
- Run `Hemati.scr /c` to open the Settings dialog directly.

Customizing the ASCII Art (Optional)
------------------------------------
The Hemati wordmark is embedded inside Hemati.scr. If you ever want to change
it without rebuilding, place a UTF-8 `screensaver.txt` file in the same folder
as `Hemati.scr`.

Uninstalling
------------
Double-click "Uninstall-Hemati-Screensaver.bat" (or delete
C:\Windows\System32\Hemati.scr).
