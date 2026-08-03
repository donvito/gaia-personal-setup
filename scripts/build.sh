#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p bin dist

VERSION="${VERSION:-0.2.0}"
go mod tidy
go build -ldflags "-s -w -X main.version=${VERSION}" -o bin/gaia-setup-personal ./cmd/gaia-setup-personal

GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w -X main.version=${VERSION}" -o dist/gaia-setup-personal-darwin-arm64 ./cmd/gaia-setup-personal
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION}" -o dist/gaia-setup-personal-darwin-amd64 ./cmd/gaia-setup-personal
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION}" -o dist/gaia-setup-personal-linux-amd64 ./cmd/gaia-setup-personal
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X main.version=${VERSION}" -o dist/gaia-setup-personal-windows-amd64.exe ./cmd/gaia-setup-personal

copy_common() {
  local d="$1"
  mkdir -p "$d/ui" "$d/templates" "$d/examples" "$d/docs"
  cp ui/wizard.html "$d/ui/"
  cp -R templates/* "$d/templates/" 2>/dev/null || true
  cp examples/wizard.sample.json "$d/examples/" 2>/dev/null || true
  cp README.md LICENSE "$d/" 2>/dev/null || true
  if [[ -f docs/user-guide.html ]]; then
    cp docs/user-guide.html "$d/docs/"
  fi
}

bundle_mac() {
  local name="$1" bin="$2"
  local d="dist/${name}-bundle"
  rm -rf "$d"
  mkdir -p "$d"
  copy_common "$d"
  cp "$bin" "$d/gaia-setup-personal"
  chmod +x "$d/gaia-setup-personal"
  cp "packaging/macos/Start GAIA Personal Setup.command" "$d/"
  chmod +x "$d/Start GAIA Personal Setup.command"
}

bundle_mac gaia-setup-personal-darwin-arm64 dist/gaia-setup-personal-darwin-arm64
bundle_mac gaia-setup-personal-darwin-amd64 dist/gaia-setup-personal-darwin-amd64

# linux
d=dist/gaia-setup-personal-linux-amd64-bundle
rm -rf "$d" && mkdir -p "$d"
copy_common "$d"
cp dist/gaia-setup-personal-linux-amd64 "$d/gaia-setup-personal"
chmod +x "$d/gaia-setup-personal"
cat > "$d/start-gaia-personal-setup.sh" <<'EOF'
#!/usr/bin/env bash
cd "$(dirname "$0")"
exec ./gaia-setup-personal wizard
EOF
chmod +x "$d/start-gaia-personal-setup.sh"

# windows
d=dist/gaia-setup-personal-windows-amd64-bundle
rm -rf "$d" && mkdir -p "$d"
copy_common "$d"
cp dist/gaia-setup-personal-windows-amd64.exe "$d/gaia-setup-personal.exe"
cp "packaging/windows/Start GAIA Personal Setup.bat" "$d/"

chmod +x "Start GAIA Personal Setup.command" "packaging/macos/Start GAIA Personal Setup.command" 2>/dev/null || true

echo "OK v${VERSION}"
ls -la bin dist | head -50
echo
echo "User double-clicks:"
echo "  macOS:   Start GAIA Personal Setup.command"
echo "  Windows: Start GAIA Personal Setup.bat  (or gaia-setup-personal.exe)"
