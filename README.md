# GAIA Personal Setup

**Customer-facing installer** for running one or more private AI assistants on **your computer** as Docker containers.

> Powered by open-source [Hermes Agent](https://hermes-agent.nousresearch.com/) (Nous Research).  
> This product is **not** part of the Hermes upstream repo and is **not** an official Nous product.

## What customers get

- Install **multiple assistants** side by side (work / personal / family)
- Each assistant = **one Docker container** + **one private data folder**
- **Choose folders** on the PC each assistant may read (or write)
- Own LLM API key (BYOK) and own Telegram/Discord bot
- Local dashboard per assistant (`http://127.0.0.1:…`)

```text
Your PC
├── GAIA-Personal/
│   ├── instances.json
│   └── instances/
│         ├── work/          → container gaia-personal-work
│         └── home/          → container gaia-personal-home
│
├── ~/Documents/Projects  ──mounted──▶  /mnt/gaia/projects  (ro/rw)
└── ~/Downloads           ──mounted──▶  /mnt/gaia/downloads
```

## Prerequisites

1. [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Windows/Mac) or Docker Engine (Linux)
2. Internet (pull image + call your LLM provider)
3. ~2 GB free RAM per assistant (cloud models)

## Quick start

```bash
cd gaia-setup-personal
go build -o bin/gaia-setup-personal ./cmd/gaia-setup-personal

./bin/gaia-setup-personal doctor
./bin/gaia-setup-personal init
./bin/gaia-setup-personal wizard    # http://127.0.0.1:8788
```

### CLI with folder mounts

```bash
./bin/gaia-setup-personal provision \
  --id work \
  --name "Work assistant" \
  --openrouter-key "sk-or-..." \
  --telegram-token "123:ABC" \
  --dashboard-pass "longpassword1" \
  --folder ~/Documents/Work:ro \
  --folder ~/Downloads:rw

./bin/gaia-setup-personal list
./bin/gaia-setup-personal folders work
./bin/gaia-setup-personal open work
```

`:ro` = read-only (default if you omit suffix and leave default).  
`:rw` = read-write.

### JSON payload

See `examples/wizard.sample.json` — includes a `folders` array:

```json
"folders": [
  { "hostPath": "~/Documents/Projects", "readOnly": true, "label": "Projects" },
  { "hostPath": "~/Downloads", "readOnly": false, "label": "Downloads" }
]
```

## Folder access model

| Mount | Purpose |
|-------|---------|
| `instances/<id> → /opt/data` | Private Hermes home (always) |
| Customer folders → `/mnt/gaia/<label>` | Optional; you pick per assistant |

**Safety defaults**

- UI defaults new folders to **read-only**
- Refuses mounting `/`, `/etc`, `docker.sock`, etc.
- Containers bind dashboard/API to **127.0.0.1** only
- Changing folders later requires recreate (`destroy` + `provision`)

## Commands

| Command | Description |
|---------|-------------|
| `doctor` | Docker + paths |
| `init` | Create `~/GAIA-Personal` |
| `wizard` | End-user UI on loopback **8788** |
| `provision` | Create assistant + mounts |
| `list` | All assistants |
| `folders <id>` | Show mounts |
| `start` / `stop` / `destroy` / `open` | Lifecycle |

## Data location

- Default home: `~/GAIA-Personal` (override `GAIA_HOME` or `GAIA_PERSONAL_HOME`)
- Windows: `%USERPROFILE%\GAIA-Personal`

## Relationship to other repos

| Repo | Role |
|------|------|
| `gaia-setup` | Internal/operator-oriented scaffold |
| **`gaia-setup-personal`** | **What you ship to end users** |
| `hermes-agent` (Nous) | Engine image only — `docker pull` |

## License

MIT for this installer. Hermes Agent remains separately licensed by Nous Research.
