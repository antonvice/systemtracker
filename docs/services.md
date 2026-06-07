# Service Manifests

Services live in `services/*.yaml`. IDs should be lowercase with dashes or underscores.

To create a new service:

1. Copy one of the examples from `docs/examples/` or duplicate an existing file in `services/`.
2. Change `id`, `name`, `group`, `kind`, and `cwd`.
3. Add `start`, `stop`, `status`, and either `log_file` or `logs`.
4. Add right-panel buttons under `commands`.
5. Restart SystemTracker or click Refresh.

Templates are intentionally not inside `services/`, because every YAML file in `services/` is treated as live and status-checked. Put unfinished examples in `docs/examples/`; copy them into `services/` only when they are real.

## Process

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
  - id: rclone-remotes
    label: Rclone remotes
    run: rclone listremotes
```

## SSH

SystemTracker uses your existing SSH config and keys. It does not store passwords.

```yaml
id: gpubox-stream
name: GPUBox Stream
group: Europlast
kind: ssh
host: gpu
cwd: ~/gdrive_worker
start: ./scripts/gpu_stream_service.fish --batch-size 12 --download-workers 3
stop: systemctl --user stop gdrive-worker-europlast.service
status: systemctl --user status gdrive-worker-europlast.service --no-pager
logs: journalctl --user -u gdrive-worker-europlast.service -f
commands:
  - id: gpu
    label: GPU
    run: nvidia-smi
```

## Docker

Docker examples live in `docs/examples/docker-service.yaml`. Copy one into `services/` only after replacing the container name.

```yaml
id: portal-container
name: Portal Container
group: Docker
kind: docker
cwd: /tmp
container: portal
start: docker start portal
stop: docker stop portal
status: docker inspect -f '{{.State.Status}}' portal
logs: docker logs -f --tail 200 portal
```

## Launchd

Launchd examples live in `docs/examples/launchd-service.yaml`. Copy one into `services/` only after replacing the label and plist path.

```yaml
id: mac-agent
name: Mac Agent
group: macOS
kind: launchd
cwd: /tmp
label: com.example.agent
start: launchctl kickstart -k gui/$(id -u)/com.example.agent
stop: launchctl bootout gui/$(id -u)/com.example.agent
status: launchctl print gui/$(id -u)/com.example.agent
```

## Statuses

The HUD maps command output into `running`, `stopped`, `failed`, or `unknown`. Output containing `running`, `active (running)`, or `pid=` is treated as running. Output containing `not running`, `inactive`, `dead`, `exited`, or `stopped` is treated as stopped.
