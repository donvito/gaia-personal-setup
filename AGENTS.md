# AGENTS.md

## Project overview

`gaia-setup-personal` is a **Go** CLI + local web wizard (module
`github.com/donvitocodes/gaia-setup-personal`, Go 1.22, only dependency is
`spf13/cobra`). It is a customer-facing installer that provisions one or more
private AI assistants on the user's computer, where **each assistant is a Docker
container** running the open-source Hermes Agent image
(`nousresearch/hermes-agent:latest`).

Entry point: `cmd/gaia-setup-personal/main.go`. Key packages live under
`internal/` (`config`, `provision`, `dockerx`, `wizard`, `backup`).

There is a single service/binary with two run modes:

- **CLI** — subcommands `doctor`, `init`, `provision`, `list`, `start`, `stop`,
  `destroy`, `open`, `folders`, `update`, `backups`, `version`.
- **Web wizard** — `wizard` subcommand serves a loopback web UI + JSON API on
  `http://127.0.0.1:8788` (management dashboard at `/`, setup wizard at
  `/setup`). Running with no args defaults to `wizard`.

Standard commands are documented in `README.md` (see "Quick start
(developers)"). CI (`.github/workflows/ci.yml`) just builds the binary, runs
`version`/`doctor`, and runs `scripts/build.sh`.

Common commands (run from repo root):

- Build: `go build -o bin/gaia-setup-personal ./cmd/gaia-setup-personal`
- Lint / vet: `go vet ./...` (`gofmt -l .` currently reports pre-existing
  unformatted files; do not reformat unrelated code)
- Test: `go test ./...` (only `internal/config` has tests today)
- Run: `./bin/gaia-setup-personal doctor` then `provision` / `wizard`

## Cursor Cloud specific instructions

- **Docker is required** to actually provision/start/list assistant containers
  (`provision`, `start`, `list`, the wizard's start/update actions). `doctor`
  reports Docker status. Build/vet/test do NOT need Docker.
- **Start the Docker daemon manually** — this VM has no systemd, so `dockerd` is
  not auto-started on boot. Start it (backgrounded, e.g. in a tmux session) and
  make the socket usable by the `ubuntu` user for the current shell:

  ```bash
  sudo dockerd > /var/log/dockerd.log 2>&1 &
  sleep 5
  sudo chmod 666 /var/run/docker.sock   # group membership only applies to new logins; chmod is reliable in-session
  docker info   # verify
  ```

- **cgroup v2 "threaded root" workaround (do not remove).** This VM's cgroup-v2
  namespace root is `domain threaded`, so the **memory controller cannot be
  applied to any container cgroup**. The app hard-codes `docker run --memory 2g`,
  which otherwise fails with:
  `cannot enter cgroupv2 "/sys/fs/cgroup/docker" with domain controllers -- it is in threaded mode`.
  The environment ships a fix that is baked into the VM image and must stay in
  place:
  - `/etc/docker/daemon.json` sets `"default-runtime": "nomem"` (plus
    `storage-driver: fuse-overlayfs` and `features.containerd-snapshotter:false`,
    required for Docker 29 + fuse-overlayfs).
  - `/usr/local/bin/runc-nomem` is a thin `runc` wrapper that strips the memory
    limit from each container's OCI spec before calling the real `/usr/bin/runc`.
  Net effect: `--memory` limits are silently **not enforced** here, but
  containers start normally. If containers fail with the "threaded mode" / "domain
  controllers" error, confirm `docker info` shows `Default Runtime: nomem` and
  that `daemon.json` + the wrapper are present, then restart `dockerd`.
- **GAIA_HOME**: assistant data + manifest live under `~/GAIA-Personal` by
  default (override with `GAIA_HOME`). Provisioned instances persist across
  runs; use `list` to see them and `destroy <id> --delete-data` to reset.
- **First `provision` pulls `nousresearch/hermes-agent:latest`** (a large public
  image). It is already cached in the VM image; expect a slow pull only on a cold
  cache. Use `--skip-pull` to skip pulling when iterating.
- **Ports**: an assistant's dashboard maps container `9119` → host `9121+` and
  API `8642` → host `8643+`, bound to `127.0.0.1`. The dashboard URL uses
  `http://<id>.localhost:<port>` (resolves to loopback); it is protected by HTTP
  basic auth using the dashboard user/password chosen at provision time.
