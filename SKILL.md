---
name: create-system
description: Create or update SystemTracker service YAML manifests for local scripts, SSH remotes, Docker containers, and macOS launchd jobs. Use when the user says /create-system, create a SystemTracker config, add this repo/service/system to SystemTracker, port a runner/daemon/script into SystemTracker, or asks how to add right-panel tools/buttons/wrappers for SystemTracker.
---

# Create System

## Goal

Create a valid SystemTracker YAML manifest for the current repo or described service, then explain how to install it into SystemTracker and use the right-panel commands.

SystemTracker active manifests live in:

```text
/Users/antonvice/Documents/systemtracker/services/*.yaml
```

Unfinished templates/examples belong outside the active folder, usually:

```text
/Users/antonvice/Documents/systemtracker/docs/examples/
```

Every YAML file in `services/` is live and status-checked. Do not put placeholders there.

## Workflow

1. Inspect the repo before writing YAML:
   - `pwd`, `git status --short`
   - `rg --files`
   - likely docs: `README*`, `launch.md`, `docs/*`
   - manifests: `pyproject.toml`, `package.json`, `go.mod`, `docker-compose.yml`, `Dockerfile`
   - scripts: `scripts/*`, `bin/*`, `*.fish`, `*.sh`
2. Identify the service type:
   - `process`: local long-running script or daemon wrapper
   - `ssh`: remote service over an SSH alias such as `gpu`
   - `docker`: existing container
   - `launchd`: macOS user service/agent
3. Prefer existing wrappers with `--status`, `--stop`, `--log-file`, and `--pid-file`.
4. Verify paths before writing:
   - local: `test -d "$cwd"` and `test -x ./script`
   - SSH: `ssh host 'cd path && pwd && test -x ./script'`
5. Create or update one manifest in SystemTracker `services/`, unless the user only wants a template.
6. Validate YAML and avoid unquoted commands containing `:`, `{}`, `[]`, `#`, or leading special characters.
7. Run a harmless status command if safe. Do not start/stop production jobs unless the user asks.

## Manifest Schema

Use this shape:

```yaml
id: local-stream-drive
name: Local GDrive Stream
group: Europlast
kind: process
cwd: /Users/antonvice/Documents/gdrive_worker
start: ./scripts/local_stream_drive.fish --batch-size 3 --download-workers 2
stop: ./scripts/local_stream_drive.fish --stop
status: ./scripts/local_stream_drive.fish --status
log_file: .local/logs/local_stream_drive.log
pid_file: .local/local_stream_drive.pid
commands:
  - id: install
    label: Install deps
    run: uv sync --python 3.12
  - id: tail-log
    label: Tail log
    run: tail -80 .local/logs/local_stream_drive.log
```

Required:
- `id`: lowercase letters, digits, dashes, or underscores
- `name`
- `group`
- `kind`: `process`, `ssh`, `docker`, or `launchd`

Useful fields:
- `cwd`: command working directory
- `host`: SSH alias for `kind: ssh`
- `start`, `stop`, `restart`, `status`
- `log_file`: local file to tail
- `logs`: command to stream logs, often SSH `journalctl -f`
- `pid_file`: local PID state
- `container`: Docker container name
- `label`: launchd label
- `commands`: right-panel buttons

## Right-Panel Buttons

Add buttons under `commands`. Each command is run in the service context:

```yaml
commands:
  - id: disk
    label: Disk
    run: df -h
  - id: gpu
    label: GPU
    run: nvidia-smi
  - id: report
    label: Report
    run: ./scripts/report.fish --today
```

Button rules:
- Keep `id` stable and lowercase.
- Keep `label` short, usually 1-3 words.
- Use wrappers for complex actions. Prefer `./scripts/foo.fish --status` over huge inline commands.
- Add an `install` command when setup is useful. SystemTracker maps a command with `id: install` to the Install button.
- Quote commands with YAML-sensitive characters:

```yaml
run: "rclone lsf --drive-root-folder-id abc gdrive:"
run: "docker ps --format 'table {{.Names}}\t{{.Status}}'"
```

## Wrapper Pattern

When a repo does not have a good wrapper, recommend creating one instead of stuffing logic into YAML.

Good wrapper behavior:
- `./scripts/my_service.fish` starts the service
- `./scripts/my_service.fish --status` prints `running: pid=123` or `not running`
- `./scripts/my_service.fish --stop` stops it
- `--foreground` runs attached for debugging
- `--pid-file` and `--log-file` can override state paths

SystemTracker works best when start returns quickly after creating a long-running process, and logs go to a stable file.

## SSH Services

Use local SSH config aliases and keys. Do not store passwords.

```yaml
id: gpubox-stream
name: GPUBox Stream
group: Europlast
kind: ssh
host: gpu
cwd: ~/gpu-work/gdrive_worker
start: ./scripts/gpu_stream_service.fish --batch-size 12 --download-workers 3
stop: systemctl --user stop gdrive-worker-europlast.service
status: systemctl --user status gdrive-worker-europlast.service --no-pager
logs: journalctl --user -u gdrive-worker-europlast.service -f
commands:
  - id: gpu
    label: GPU
    run: nvidia-smi
```

Verify remote paths:

```bash
ssh gpu 'cd ~/gpu-work/gdrive_worker && pwd'
```

## Output

When done, report:
- manifest path
- service id/name/type
- start/stop/status/log behavior
- right-panel buttons added
- validation run
- any commands intentionally not executed

Keep the final answer concise and include the exact app refresh/reopen step:

```bash
cd /Users/antonvice/Documents/systemtracker
./bin/systemtracker
```
