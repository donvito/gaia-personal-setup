# Packaging notes (not automated yet)

## Windows
- Wrap `dist/gaia-setup-windows-amd64-bundle/` with Inno Setup or NSIS.
- Install to `%LocalAppData%\GAIA\setup\`
- Shortcut: `gaia-setup.exe wizard`
- Prerequisite check: Docker Desktop

## macOS
- `.dmg` containing `gaia-setup` + `ui/` + `templates/`
- Or `brew` tap later

## Tauri (optional v0.2)
- Embed `ui/wizard.html` as the primary window
- Call CLI or internal Rust/Go provision via sidecar

Do not bundle the Hermes binary — only pull `nousresearch/hermes-agent` via Docker.
