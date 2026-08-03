# Releasing GAIA Personal Setup

Brand: https://donvitocodes.com  
Repo releases power both **GitHub Downloads** and your **website** links.

## One-time GitHub setup

1. Push this repo to GitHub (public or private).
2. Ensure Actions are enabled: **Settings → Actions → Allow**.
3. No extra secrets needed for public releases (`GITHUB_TOKEN` is enough).

If the repo is under an org with restricted Actions, allow `softprops/action-gh-release`.

## Create a release (recommended)

```bash
# 1) Commit everything on main
git status
git push origin main

# 2) Tag a version (semver)
git tag v0.2.1
git push origin v0.2.1
```

That triggers **Release** workflow:

- builds Mac / Windows / Linux bundles
- uploads zip + tar.gz + SHA256SUMS
- creates a GitHub Release with install notes

## Manual run (no tag push)

GitHub → **Actions** → **Release** → **Run workflow**

- Tag: `v0.2.1`
- Optional: mark pre-release

## What users download

| User | Asset |
|------|--------|
| Mac M1/M2/M3/M4 | `gaia-personal-setup-darwin-arm64-vX.Y.Z.zip` |
| Mac Intel | `gaia-personal-setup-darwin-amd64-vX.Y.Z.zip` |
| Windows | `gaia-personal-setup-windows-amd64-vX.Y.Z.zip` |
| Linux x64 | `gaia-personal-setup-linux-amd64-vX.Y.Z.tar.gz` |
| Linux ARM | `gaia-personal-setup-linux-arm64-vX.Y.Z.tar.gz` |

Each zip contains double-click starters + `docs/user-guide.html`.

## Link from donvitocodes.com

Use stable GitHub release asset URLs:

```text
https://github.com/<you>/<repo>/releases/latest/download/gaia-personal-setup-darwin-arm64-vX.Y.Z.zip
```

For a “latest” button without hardcoding the version, either:

1. Use GitHub’s `/releases/latest` page, or
2. Publish a small JSON on your site that CI updates, or
3. Use release asset names **without** the version suffix (optional future change).

Checksums: attach or host `SHA256SUMS.txt` from the same release.

### Example website copy

```html
<a href="https://github.com/<you>/<repo>/releases/latest">
  Download GAIA Personal AI Assistant
</a>
```

Or direct file links after each release.

## Local dry-run

```bash
VERSION=0.2.1 ./scripts/build.sh
ls -lah dist/
```

## Version string

`scripts/build.sh` injects `main.version` from `VERSION` env  
(the Release workflow sets this from the git tag, e.g. `v0.2.1` → `0.2.1`).

## Signing (later)

- macOS: Apple Developer ID + notarization (reduces Gatekeeper friction)
- Windows: code signing cert (reduces SmartScreen warnings)

Unsigned builds still work with right-click → Open / More info → Run anyway.
