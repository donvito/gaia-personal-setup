#!/usr/bin/env bash
# Build binaries + user bundles + zip/tar archives for private / commercial distribution.
# Do not upload dist/* to GitHub Releases (those are source-only).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p bin dist

VERSION="${VERSION:-0.2.0}"
# Strip leading v if present for display, keep both.
VERSION_NUM="${VERSION#v}"
PRODUCT="gaia-personal-setup"
BRAND_URL="https://donvitocodes.com"

LDFLAGS="-s -w -X main.version=${VERSION_NUM}"

echo "==> Building GAIA Personal Setup v${VERSION_NUM}"
go mod tidy
go build -ldflags "$LDFLAGS" -o bin/gaia-setup-personal ./cmd/gaia-setup-personal

GOOS=darwin GOARCH=arm64 go build -ldflags "$LDFLAGS" -o dist/gaia-setup-personal-darwin-arm64 ./cmd/gaia-setup-personal
GOOS=darwin GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/gaia-setup-personal-darwin-amd64 ./cmd/gaia-setup-personal
GOOS=linux  GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/gaia-setup-personal-linux-amd64 ./cmd/gaia-setup-personal
GOOS=linux  GOARCH=arm64 go build -ldflags "$LDFLAGS" -o dist/gaia-setup-personal-linux-arm64 ./cmd/gaia-setup-personal
GOOS=windows GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/gaia-setup-personal-windows-amd64.exe ./cmd/gaia-setup-personal

copy_common() {
  local d="$1"
  mkdir -p "$d/ui" "$d/templates" "$d/examples" "$d/docs"
  cp ui/wizard.html "$d/ui/"
  if [[ -f ui/dashboard.html ]]; then
    cp ui/dashboard.html "$d/ui/"
  fi
  cp -R templates/* "$d/templates/" 2>/dev/null || true
  cp examples/wizard.sample.json "$d/examples/" 2>/dev/null || true
  cp README.md LICENSE "$d/" 2>/dev/null || true
  if [[ -f docs/user-guide.html ]]; then
    cp docs/user-guide.html "$d/docs/"
  fi
  # Pointer files so unzipped folder is obvious for non-technical users
  cat > "$d/00-START-HERE.txt" <<EOF
========================================
  START HERE
  GAIA Personal AI Assistant Setup v${VERSION_NUM}
  ${BRAND_URL}
========================================

1) Install Docker Desktop and open it
   https://www.docker.com/products/docker-desktop/

2) Double-click:

   Mac:     Start GAIA Personal Setup.command
   Windows: Start GAIA Personal Setup.bat
   Linux:   start-gaia-personal-setup.sh

   Mac tip: if blocked, right-click → Open → Open

3) Keep the small window open. Browser opens setup.

4) Help: open docs/user-guide.html

----------------------------------------
Do NOT double-click "gaia-setup-personal"
or "gaia-setup-personal.exe" first.
Use the Start file above — it runs the app.
----------------------------------------
EOF
  cp "$d/00-START-HERE.txt" "$d/WHERE-TO-START.txt"
  if [[ -f packaging/START-HERE.txt ]]; then
    # keep packaging copy as template reference only
    true
  fi
}

bundle_unix() {
  local name="$1" bin="$2" starter="$3"
  local d="dist/${name}"
  rm -rf "$d"
  mkdir -p "$d"
  copy_common "$d"
  cp "$bin" "$d/gaia-setup-personal"
  chmod +x "$d/gaia-setup-personal"
  if [[ -n "$starter" && -f "$starter" ]]; then
    cp "$starter" "$d/"
    chmod +x "$d/$(basename "$starter")"
  fi
}

# macOS
bundle_unix "gaia-personal-setup-darwin-arm64" \
  dist/gaia-setup-personal-darwin-arm64 \
  "packaging/macos/Start GAIA Personal Setup.command"
bundle_unix "gaia-personal-setup-darwin-amd64" \
  dist/gaia-setup-personal-darwin-amd64 \
  "packaging/macos/Start GAIA Personal Setup.command"

# Linux
for arch in amd64 arm64; do
  d="dist/gaia-personal-setup-linux-${arch}"
  rm -rf "$d" && mkdir -p "$d"
  copy_common "$d"
  cp "dist/gaia-setup-personal-linux-${arch}" "$d/gaia-setup-personal"
  chmod +x "$d/gaia-setup-personal"
  cat > "$d/start-gaia-personal-setup.sh" <<'EOF'
#!/usr/bin/env bash
cd "$(dirname "$0")"
exec ./gaia-setup-personal wizard
EOF
  chmod +x "$d/start-gaia-personal-setup.sh"
done

# Windows
d="dist/gaia-personal-setup-windows-amd64"
rm -rf "$d" && mkdir -p "$d"
copy_common "$d"
cp dist/gaia-setup-personal-windows-amd64.exe "$d/gaia-setup-personal.exe"
cp "packaging/windows/Start GAIA Personal Setup.bat" "$d/"

# Archives for website / store downloads (not for GitHub Releases)
rm -f dist/*.zip dist/*.tar.gz dist/SHA256SUMS.txt 2>/dev/null || true
(
  cd dist
  for dir in gaia-personal-setup-darwin-arm64 \
             gaia-personal-setup-darwin-amd64 \
             gaia-personal-setup-linux-amd64 \
             gaia-personal-setup-linux-arm64 \
             gaia-personal-setup-windows-amd64; do
    if [[ ! -d "$dir" ]]; then
      continue
    fi
    if [[ "$dir" == *windows* ]]; then
      zip -qry "${dir}-v${VERSION_NUM}.zip" "$dir"
    else
      tar -czf "${dir}-v${VERSION_NUM}.tar.gz" "$dir"
      # Also zip for users who prefer zip on Mac
      zip -qry "${dir}-v${VERSION_NUM}.zip" "$dir"
    fi
  done

  # Checksums for website verification
  {
    echo "# GAIA Personal Setup v${VERSION_NUM}"
    echo "# Brand: ${BRAND_URL}"
    if command -v shasum >/dev/null 2>&1; then
      shasum -a 256 *.zip *.tar.gz 2>/dev/null || true
    else
      sha256sum *.zip *.tar.gz 2>/dev/null || true
    fi
  } > SHA256SUMS.txt
)

chmod +x "Start GAIA Personal Setup.command" \
  "packaging/macos/Start GAIA Personal Setup.command" 2>/dev/null || true

echo
echo "OK v${VERSION_NUM}"
echo "Archives:"
ls -lh dist/*.{zip,tar.gz,txt} 2>/dev/null || ls -lh dist | head -40
echo
echo "User double-clicks:"
echo "  macOS:   Start GAIA Personal Setup.command"
echo "  Windows: Start GAIA Personal Setup.bat  (or gaia-setup-personal.exe)"
echo "Website:  ${BRAND_URL}"
