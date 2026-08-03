#!/bin/bash
# GAIA Personal AI Assistant — double-click starter (macOS)
# Brand: https://donvitocodes.com
set -euo pipefail
cd "$(dirname "$0")"

clear 2>/dev/null || true
echo "============================================"
echo "  GAIA Personal AI Assistant Setup"
echo "  donvitocodes.com"
echo "============================================"
echo
echo "Starting setup… your browser should open."
echo "Keep this window open while you use setup."
echo

BIN=""
for candidate in \
  "./gaia-setup-personal" \
  "./bin/gaia-setup-personal" \
  "./gaia-setup-personal-darwin-arm64" \
  "./gaia-setup-personal-darwin-amd64"
do
  if [[ -x "$candidate" ]]; then
    BIN="$candidate"
    break
  fi
done

if [[ -z "$BIN" ]]; then
  echo "ERROR: Could not find the GAIA setup app in this folder."
  echo "Please re-download GAIA Personal Setup from donvitocodes.com"
  echo
  read -r -p "Press Enter to close…"
  exit 1
fi

# Ensure executable bit (Finder downloads sometimes strip it)
chmod +x "$BIN" 2>/dev/null || true

# Prefer bundled UI next to this launcher
export PATH="$PWD:$PATH"

if ! command -v docker >/dev/null 2>&1; then
  echo "NOTE: Docker Desktop is not detected yet."
  echo "Install it from: https://www.docker.com/products/docker-desktop/"
  echo "You can still open setup, but Launch needs Docker running."
  echo
fi

exec "$BIN" wizard
