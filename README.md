# manus-cli

Command-line interface for the [Manus AI](https://manus.ai) API — create tasks, manage files, and automate workflows without leaving your terminal.

![CI](https://github.com/leechael/manus-cli/actions/workflows/go-ci.yml/badge.svg)
![GitHub release](https://img.shields.io/github/v/release/leechael/manus-cli)

---

## Quick Start

```bash
# 1. Download the latest release
gh release download -R leechael/manus-cli --pattern "manus-cli-*.tar.gz"

# 2. Extract and add to PATH
tar -xzf manus-cli-*.tar.gz && mv manus-cli /usr/local/bin/

# 3. Configure and verify
export MANUS_API_KEY="<your-api-key>"
manus-cli status
```

---

## Install

Download the latest binary from [GitHub Releases](https://github.com/leechael/manus-cli/releases):

```bash
gh release download -R leechael/manus-cli --pattern "manus-cli-*.tar.gz"
```

To pin a specific version:

```bash
TAG="vX.Y.Z"
gh release download "$TAG" -R leechael/manus-cli --pattern "manus-cli-*.tar.gz"
```

Extract the archive for your platform and place `manus-cli` in your `PATH`.

---

## Configuration

Set your Manus API key via environment variable:

```bash
export MANUS_API_KEY="<your-api-key>"
```

Validate setup before use:

```bash
manus-cli status
manus-cli status --json
```

---

## Commands

| Command | Description |
|---|---|
| `status` | Check credentials and API connectivity |
| `task create` | Create a new task |
| `task list` / `ls` | List tasks with filters |
| `task get <id>` | Get a single task |
| `task update <id>` | Update task metadata |
| `task delete <id>` | Delete a task |
| `project create` | Create a new project |
| `project list` / `ls` | List projects |
| `file create` | Create a file record (returns presigned upload URL) |
| `file list` / `ls` | List recent files |
| `file get <id>` | Get file details |
| `file delete <id>` | Delete a file |
| `webhook create` | Register a webhook URL |
| `webhook delete <id>` | Remove a webhook |

### Output modes

- `--json` — machine-readable JSON output
- `--plain` — tab-separated stable output
- `--jq` with `--json` — filtered JSON output
- Human hints go to stderr, data to stdout

---

## Usage examples

```bash
# status
manus-cli status
manus-cli status --json

# tasks
manus-cli task create --prompt "Research quantum computing"
manus-cli task list --json
manus-cli task list --status completed --limit 10
manus-cli task get task_abc123 --json
manus-cli task update task_abc123 --title "New Title"
manus-cli task delete task_abc123

# projects
manus-cli project create --name "My Project" --instruction "Be concise"
manus-cli project list --json

# files
manus-cli file create --filename "data.csv"
manus-cli file list --json
manus-cli file get file_abc123
manus-cli file delete file_abc123

# webhooks
manus-cli webhook create --url "https://example.com/webhook"
manus-cli webhook delete wh_abc123

# filtering with jq
manus-cli task list --json --jq '.[].id'
```

---

## Development

```bash
git clone git@github.com:leechael/manus-cli.git
cd manus-cli

make build        # build to bin/manus-cli
make test         # unit tests
make bdd-test     # BDD tests
make ci           # full CI check (fmt + vet + test + build)
make fmt          # auto-format Go source
make cross-build  # build all platforms
```

---

## License

MIT
