# Packaging — click-to-start installers

Brand: https://donvitocodes.com  
Product: **GAIA Personal AI Assistant**

## User experience (target)

Non-technical users should **double-click** one file:

| Platform | Double-click this |
|----------|-------------------|
| macOS | `Start GAIA Personal Setup.command` |
| Windows | `Start GAIA Personal Setup.bat` |
| Either | `gaia-setup-personal` / `.exe` (no args opens wizard) |

That opens the browser setup page at `http://127.0.0.1:8788`.

Users should **not** need Terminal for first-time setup.

## Bundle layout

```text
GAIA-Personal-Setup/
├── Start GAIA Personal Setup.command   # macOS
├── Start GAIA Personal Setup.bat       # Windows
├── gaia-setup-personal(.exe)           # app binary
├── ui/wizard.html
├── templates/
├── docs/user-guide.html
├── README.md
└── LICENSE
```

## macOS notes

1. First open: right-click → **Open** if Gatekeeper blocks unsigned apps.
2. `.command` files open Terminal — leave that window open during setup.
3. Later: sign + notarize for smooth double-click without warnings.
4. Optional next step: wrap in a `.app` / `.dmg` with an icon.

## Windows notes

1. Double-click the `.bat` or the `.exe`.
2. SmartScreen may warn on unsigned builds — “More info” → Run anyway (until signed).
3. Next step: Inno Setup / NSIS installer that:
   - installs to `%LocalAppData%\GAIA\Personal\`
   - creates Start Menu + Desktop shortcuts to the `.bat` or `.exe`
   - checks for Docker Desktop and links to download if missing

## Build bundles

```bash
./scripts/build.sh
```

Bundles land in `dist/*-bundle/` with launchers copied in.

## Do not bundle

- Hermes Agent source/binary — only `docker pull nousresearch/hermes-agent`
- Docker Desktop itself (link users to install it)
