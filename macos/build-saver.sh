#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_DIR="${1:-${SCRIPT_DIR}/build}"
BUNDLE="${OUT_DIR}/Hemati.saver"
MACOS_DIR="${BUNDLE}/Contents/MacOS"
SWIFT_SRC="${SCRIPT_DIR}/HematiSaverView.swift"
PLIST="${SCRIPT_DIR}/Info.plist"

if ! command -v swiftc >/dev/null 2>&1; then
  echo "Error: swiftc not found. Install Xcode Command Line Tools with: xcode-select --install" >&2
  exit 1
fi

SDK_PATH="$(xcrun --show-sdk-path --sdk macosx)"
rm -rf "${BUNDLE}"
mkdir -p "${MACOS_DIR}"
cp "${PLIST}" "${BUNDLE}/Contents/Info.plist"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

COMMON_FLAGS=(
  -swift-version 5
  -O
  -sdk "${SDK_PATH}"
  -emit-library
  -Xlinker -bundle
  -framework ScreenSaver
  -framework AppKit
  -framework CoreGraphics
  -framework QuartzCore
)

echo "Building Hemati.saver (arm64 + x86_64 universal bundle)..."
if swiftc "${COMMON_FLAGS[@]}" -target arm64-apple-macos12.0 "${SWIFT_SRC}" -o "${TMP_DIR}/Hemati-arm64" 2>/dev/null \
   && swiftc "${COMMON_FLAGS[@]}" -target x86_64-apple-macos12.0 "${SWIFT_SRC}" -o "${TMP_DIR}/Hemati-x86_64" 2>/dev/null; then
  lipo -create "${TMP_DIR}/Hemati-arm64" "${TMP_DIR}/Hemati-x86_64" -output "${MACOS_DIR}/Hemati"
  echo "Created universal binary (arm64 + x86_64)."
else
  HOST_ARCH="$(uname -m)"
  echo "Universal compile unavailable; building native ${HOST_ARCH} binary..."
  swiftc "${COMMON_FLAGS[@]}" -target "${HOST_ARCH}-apple-macos12.0" "${SWIFT_SRC}" -o "${MACOS_DIR}/Hemati"
fi

codesign --force --deep --sign - "${BUNDLE}"
echo "Built: ${BUNDLE}"
