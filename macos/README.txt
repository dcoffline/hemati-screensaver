Hemati ASCII Screensaver for macOS (Apple Silicon & Intel)
==========================================================

A native macOS (.saver) port of the Hemati ASCII screensaver, plus the
standalone TrueColor terminal CLI binary.

How to Install (Native macOS System Settings Screen Saver)
----------------------------------------------------------
Option 1 (Recommended — One Command):
  Open Terminal in this extracted folder and run:
    ./install-macos.sh

  This removes the macOS download quarantine attribute, installs Hemati.saver
  into ~/Library/Screen Savers/, refreshes the screen saver cache, and opens
  System Settings -> Screen Saver.

Option 2 (Manual):
  1. Double-click Hemati.saver (or copy it into ~/Library/Screen Savers/).
  2. If macOS warns that it is from an unidentified developer, open
     System Settings -> Privacy & Security -> scroll down -> Click "Open Anyway"
     (or run: xattr -dr com.apple.quarantine ~/Library/Screen\ Savers/Hemati.saver).
  3. Open System Settings -> Screen Saver -> select "Hemati" -> click "Options..."
     to choose your effect, theme, or animation speed.

Standalone Terminal CLI (Optional)
----------------------------------
You can also run the included universal CLI binary in any macOS terminal:
  ./hemati-screensaver
  ./hemati-screensaver --effect beams --theme hackerman

Press Space to jump to the next effect, or any other key to exit.

Customizing the ASCII Art (Optional)
------------------------------------
Place a UTF-8 `screensaver.txt` file at:
  ~/Library/Application Support/HematiScreensaver/screensaver.txt

Uninstalling
------------
Run ./uninstall-macos.sh (or delete ~/Library/Screen Savers/Hemati.saver).
