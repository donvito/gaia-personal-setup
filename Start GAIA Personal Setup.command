#!/bin/bash
# Convenience launcher at repo root (macOS Finder double-click)
# Brand: https://donvitocodes.com
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

if [[ ! -x "./bin/gaia-setup-personal" ]]; then
  echo "Building GAIA Personal Setup first…"
  if command -v go >/dev/null 2>&1; then
    mkdir -p bin
    go build -o bin/gaia-setup-personal ./cmd/gaia-setup-personal
  else
    echo "ERROR: bin/gaia-setup-personal not found and Go is not installed."
    read -r -p "Press Enter to close…"
    exit 1
  fi
fi

exec bash "./packaging/macos/Start GAIA Personal Setup.command"
