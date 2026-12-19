#!/usr/bin/env bash
set -euo pipefail

DEST_BUNDLE="${HOME}/Library/Screen Savers/Hemati.saver"
if [[ -d "${DEST_BUNDLE}" ]]; then
  rm -rf "${DEST_BUNDLE}"
  echo "Removed ${DEST_BUNDLE}"
fi
defaults delete com.hemati.screensaver 2>/dev/null || true
killall legacyScreenSaver 2>/dev/null || true
echo "Hemati Screensaver uninstalled."
