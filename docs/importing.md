# Importing Existing Scripts

For V1, importing means creating a YAML manifest that points at an existing script. The script does not need to be rewritten.

## Checklist

1. Pick a stable `cwd`.
2. Verify it exists before saving the manifest, especially over SSH:

```bash
ssh gpu 'cd ~/gpu-work/gdrive_worker && pwd'
```

3. Define a `start` command that returns quickly or starts a background/service process.
4. Define `stop` and `status` commands when possible.
5. Add either `log_file` for local files or `logs` for a command like `journalctl -f`.
6. Add useful custom commands for the right panel.

## Fish Script Pattern

If a fish script already supports `--status`, `--stop`, `--pid-file`, and `--log-file`, it is ready for SystemTracker.

```yaml
kind: process
cwd: /path/to/repo
start: ./scripts/my_worker.fish
stop: ./scripts/my_worker.fish --stop
status: ./scripts/my_worker.fish --status
log_file: .local/logs/my_worker.log
pid_file: .local/my_worker.pid
```

## Remote systemd Pattern

Use `kind: ssh` and the SSH alias from `~/.ssh/config`.

```yaml
kind: ssh
host: gpu
cwd: ~/project
start: systemctl --user start my-worker.service
stop: systemctl --user stop my-worker.service
status: systemctl --user status my-worker.service --no-pager
logs: journalctl --user -u my-worker.service -f
```

## When to Add SQLite

YAML is enough for service definitions. Add SQLite later when the app needs persistent command history, metrics, per-run timelines, notifications, or audit trails.
