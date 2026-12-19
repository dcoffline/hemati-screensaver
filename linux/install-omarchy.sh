#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -f "${SCRIPT_DIR}/screensaver.txt" ]]; then
  SRC_ART="${SCRIPT_DIR}/screensaver.txt"
else
  SRC_ART="$(cd "${SCRIPT_DIR}/.." && pwd)/screensaver.txt"
fi
DEST_DIR="${HOME}/.config/omarchy/branding"
DEST_ART="${DEST_DIR}/screensaver.txt"

if [[ ! -f "${SRC_ART}" ]]; then
  echo "Error: Could not find ${SRC_ART}" >&2
  exit 1
fi

mkdir -p "${DEST_DIR}"

if [[ -e "${DEST_ART}" || -L "${DEST_ART}" ]]; then
  BACKUP="${DEST_ART}.bak.$(date +%Y%m%d-%H%M%S)"
  cp -L "${DEST_ART}" "${BACKUP}" 2>/dev/null || true
  echo "Backed up existing screensaver.txt to ${BACKUP}"
fi

cp "${SRC_ART}" "${DEST_ART}"
echo "Installed Hemati screensaver art to ${DEST_ART}"

if command -v omarchy-launch-screensaver >/dev/null 2>&1; then
  if [[ "${1:-}" == "--test" ]]; then
    exec omarchy-launch-screensaver force
  else
    echo "Test it now with: omarchy-launch-screensaver force"
  fi
else
  echo "Note: omarchy-launch-screensaver not found on PATH."
  echo "You can run the standalone Linux terminal screensaver instead: go build -o hemati-screensaver . && ./hemati-screensaver"
fi
