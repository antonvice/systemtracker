# SystemTracker

SystemTracker is a native macOS operations HUD for long-running scripts, launchd agents, Docker containers, SSH services, and GPUBox-style remote jobs.

It is built with Go, Wails, and a WebView frontend. Service definitions are YAML manifests, so local tooling can stay simple: write a wrapper script, add a manifest, then start, stop, inspect, and tail logs from one desktop app.

## Features

- Native macOS Wails app with a neobrutalist service dashboard.
- YAML service manifests for `process`, `ssh`, `docker`, and `launchd`.
- Start, stop, restart, status, logs, and custom right-panel commands.
- PTY-backed terminal sessions for selected services.
- GPU Jobs tab for SSH/tmux job submission, status refresh, logs, and output folders.
- Log parser with colorful levels for errors, warnings, progress, skipped summaries, and completion lines.

## Requirements

- macOS
- Go
- Node.js/npm
- Wails v3 CLI

One-time setup:

```bash
brew install go
go install -v github.com/wailsapp/wails/v3/cmd/wails3@latest
export PATH="$HOME/go/bin:/opt/homebrew/bin:$PATH"
wails3 doctor
npm --prefix frontend install
```

## Run

Development:

```bash
export PATH="$HOME/go/bin:/opt/homebrew/bin:$PATH"
wails3 dev
```

Production build:

```bash
export PATH="$HOME/go/bin:/opt/homebrew/bin:$PATH"
wails3 build
./bin/systemtracker
```

## Services

SystemTracker loads active manifests from `./services` by default. Local live manifests are intentionally gitignored because they often contain machine paths, private host aliases, cloud project details, and operational commands.

Use `docs/examples/` for committed templates and copy them into `services/` locally:

```bash
mkdir -p services
cp docs/examples/docker-service.yaml services/my-container.yaml
```

Override the manifest directory:

```bash
SYSTEMTRACKER_SERVICES_DIR=/path/to/services ./bin/systemtracker
```

Manifest shape:

```yaml
id: local-worker
name: Local Worker
group: Example
kind: process
cwd: /Users/you/Documents/project
start: ./scripts/worker.fish
stop: ./scripts/worker.fish --stop
status: ./scripts/worker.fish --status
log_file: .local/logs/worker.log
pid_file: .local/worker.pid
commands:
  - id: tail-log
    label: Tail log
    run: tail -80 .local/logs/worker.log
```

See [docs/services.md](docs/services.md) and [SKILL.md](SKILL.md) for the manifest workflow.

## GPU Jobs

The GPU Jobs tab submits and monitors tmux jobs over an SSH alias, defaulting to `gpu`. Jobs are stored locally in:

```text
~/.systemtracker/gpu_jobs.json
```

Each job gets a remote output folder:

```text
~/gpu-work/<project>/.gpujobs/outputs/<job-id>
```

When mounted locally, SystemTracker maps that to:

```text
~/GPUBox/gpu-work/<project>/.gpujobs/outputs/<job-id>
```

See [docs/gpu-jobs.md](docs/gpu-jobs.md).

## Repository Hygiene

Do not commit:

- `services/*.yaml` live manifests
- `.env` files
- build outputs in `bin/`
- frontend dependencies in `frontend/node_modules/`
- generated frontend bundles in `frontend/dist/` except `.gitkeep`
- machine-local logs, state files, tokens, or cloud credentials

Before publishing, run:

```bash
rg -n -i "(token|secret|password|api[_-]?key|client_secret|refresh_token|PRIVATE KEY|ghp_|github_pat_|sk-)" .
find . -type f -size +10M -not -path './.git/*' -print
```

## Development

Useful commands:

```bash
go test ./...
npm --prefix frontend run build
wails3 generate bindings
wails3 build
```

Important paths:

- `appservice.go`: Wails service methods.
- `internal/services`: YAML manifests, command execution, status mapping, log streaming.
- `internal/terminal`: PTY-backed terminal sessions.
- `internal/gpujobs`: GPUBox/tmux job manager.
- `frontend`: WebView UI.
- `docs/examples`: safe manifest templates.

## Roadmap

See [docs/roadmap.md](docs/roadmap.md).
