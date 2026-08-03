#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p bin dist

go mod tidy
go build -ldflags "-s -w -X main.version=0.1.0" -o bin/gaia-setup-personal ./cmd/gaia-setup-personal

GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o dist/gaia-setup-personal-darwin-arm64 ./cmd/gaia-setup-personal
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o dist/gaia-setup-personal-darwin-amd64 ./cmd/gaia-setup-personal
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o dist/gaia-setup-personal-linux-amd64 ./cmd/gaia-setup-personal
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o dist/gaia-setup-personal-windows-amd64.exe ./cmd/gaia-setup-personal

bundle() {
  local name="$1" bin="$2"
  local d="dist/${name}-bundle"
  rm -rf "$d"
  mkdir -p "$d/ui" "$d/templates" "$d/examples"
  cp "$bin" "$d/"
  cp ui/wizard.html "$d/ui/"
  cp -R templates/* "$d/templates/" 2>/dev/null || true
  cp examples/wizard.sample.json "$d/examples/"
  cp README.md LICENSE "$d/"
}
bundle gaia-setup-personal-darwin-arm64 dist/gaia-setup-personal-darwin-arm64
bundle gaia-setup-personal-darwin-amd64 dist/gaia-setup-personal-darwin-amd64
bundle gaia-setup-personal-linux-amd64 dist/gaia-setup-personal-linux-amd64
# windows
d=dist/gaia-setup-personal-windows-amd64-bundle
rm -rf "$d" && mkdir -p "$d/ui" "$d/templates" "$d/examples"
cp dist/gaia-setup-personal-windows-amd64.exe "$d/gaia-setup-personal.exe"
cp ui/wizard.html "$d/ui/"
cp -R templates/* "$d/templates/" 2>/dev/null || true
cp examples/wizard.sample.json "$d/examples/"
cp README.md LICENSE "$d/"

echo "OK"; ls -la bin dist | head -40
