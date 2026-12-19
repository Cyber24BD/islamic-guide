#!/usr/bin/env bash
# Builds the Islamic Guide AppImage using wails3's AppImage tooling.
set -euo pipefail
cd "$(dirname "$0")"
BIN="islamic-guide"
cp "../../../bin/${BIN}" "./${BIN}"
cp ../../appicon.png "./${BIN}.png"
wails3 generate appimage -binary "${BIN}" -icon "${BIN}.png" \
  -desktopfile "../${BIN}.desktop" -outputdir ../../../bin \
  -builddir "$(pwd)/build"
