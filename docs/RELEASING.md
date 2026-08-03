# Releasing GAIA Personal Setup

Brand: https://donvitocodes.com

**GitHub Releases = source only.**  
Compiled Mac / Windows / Linux installers are built privately and sold (or distributed) from your website — they are **not** uploaded to GitHub.

## One-time GitHub setup

1. Push this repo to GitHub (public or private).
2. Ensure Actions are enabled: **Settings → Actions → Allow**.
3. No extra secrets needed for public source releases (`GITHUB_TOKEN` is enough).

If the repo is under an org with restricted Actions, allow `softprops/action-gh-release`.

## Create a source release (recommended)

```bash
# 1) Commit everything on main
git status
git push origin main

# 2) Tag a version (semver)
git tag v0.2.1
git push origin v0.2.1
```

That triggers the **Release** workflow, which:

- creates a GitHub Release for the tag
- relies on GitHub’s automatic **Source code** zip / tar.gz (no binary assets)

## Manual run (no tag push)

GitHub → **Actions** → **Release** → **Run workflow**

- Tag: `v0.2.1`
- Optional: mark pre-release

## Build compiled bundles for sale (private)

Run locally (or on a private CI machine). Do **not** attach the output to GitHub Releases.

```bash
VERSION=0.2.1 ./scripts/build.sh
ls -lah dist/
```

| Product | Archive |
|---------|---------|
| Mac M1/M2/M3/M4 | `gaia-personal-setup-darwin-arm64-vX.Y.Z.zip` |
| Mac Intel | `gaia-personal-setup-darwin-amd64-vX.Y.Z.zip` |
| Windows | `gaia-personal-setup-windows-amd64-vX.Y.Z.zip` |
| Linux x64 | `gaia-personal-setup-linux-amd64-vX.Y.Z.tar.gz` |
| Linux ARM | `gaia-personal-setup-linux-arm64-vX.Y.Z.tar.gz` |

Each zip contains double-click starters + `docs/user-guide.html`.

Host these on donvitocodes.com (or your store / CDN) with `SHA256SUMS.txt` if you want verification.

## Link from donvitocodes.com

Point download buttons at **your** hosted files, not GitHub release assets. Example:

```html
<a href="https://donvitocodes.com/.../gaia-personal-setup-darwin-arm64-v0.2.1.zip">
  Download for Mac (Apple Silicon)
</a>
```

You may still link the GitHub release page for source / changelog:

```html
<a href="https://github.com/<you>/<repo>/releases/latest">
  Source & changelog
</a>
```

## Version string

`scripts/build.sh` injects `main.version` from the `VERSION` env  
(e.g. `VERSION=0.2.1` → binary reports `0.2.1`). Keep the git tag and commercial bundle version in sync.

## Signing (later)

- macOS: Apple Developer ID + notarization (reduces Gatekeeper friction)
- Windows: code signing cert (reduces SmartScreen warnings)

Unsigned builds still work with right-click → Open / More info → Run anyway.
