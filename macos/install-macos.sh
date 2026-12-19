#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST_DIR="${HOME}/Library/Screen Savers"
DEST_BUNDLE="${DEST_DIR}/Hemati.saver"

if [[ -d "${SCRIPT_DIR}/Hemati.saver" ]]; then
  SRC_BUNDLE="${SCRIPT_DIR}/Hemati.saver"
else
  "${SCRIPT_DIR}/build-saver.sh" "${SCRIPT_DIR}/build"
  SRC_BUNDLE="${SCRIPT_DIR}/build/Hemati.saver"
fi

mkdir -p "${DEST_DIR}"
rm -rf "${DEST_BUNDLE}"
cp -R "${SRC_BUNDLE}" "${DEST_BUNDLE}"

# Clear Gatekeeper quarantine flag on downloaded bundles.
xattr -dr com.apple.quarantine "${DEST_BUNDLE}" 2>/dev/null || true

# Restart macOS screen saver cache so System Settings picks up the update immediately.
killall legacyScreenSaver 2>/dev/null || true
killall cfprefsd 2>/dev/null || true

echo "Installed: ${DEST_BUNDLE}"
echo "Opening System Settings -> Screen Saver..."
open "x-apple.systempreferences:com.apple.ScreenSaver-Settings.extension" 2>/dev/null \
  || open "/System/Library/PreferencePanes/DesktopScreenEffectsPref.prefPane" 2>/dev/null || true
