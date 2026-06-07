# GPU Jobs Tab

The GPU Jobs tab is for queueing and monitoring GPUBox compute jobs. It is separate from the Services tab.

## What Create Job Does

1. Reads the local repo path from the form.
2. Syncs it to GPUBox with `rsync`:

```text
gpu:~/gpu-work/<project>/
```

3. Writes a remote runner script:

```text
~/gpu-work/<project>/.gpujobs/<job-id>.sh
```

4. Starts the script in detached tmux:

```text
tmux new-session -d -s job-<job-id>
```

5. Stores local history at:

```text
~/.systemtracker/gpu_jobs.json
```

Each job also gets a dedicated output folder:

```text
~/gpu-work/<project>/.gpujobs/outputs/<job-id>
```

The runner exports `GPU_JOB_OUTPUT_DIR` and `OUTPUT_DIR` to that folder. When GPUBox is mounted locally with `mountgpu`, SystemTracker maps the same folder to:

```text
~/GPUBox/gpu-work/<project>/.gpujobs/outputs/<job-id>
```

Use the Job Output panel's Open Output button to open that mounted folder.

## Status

The tab checks:

- SSH reachability for `gpu`
- CPU core count
- RAM total/used/free
- `nvidia-smi` GPU name, VRAM, utilization, temperature, power
- tmux sessions
- per-job `.gpujobs/<job-id>.status`, `.exit`, and `.log`

If GPUBox is off, the tab shows offline and keeps existing job history.

## Job Commands

Use commands that make sense from the project root on GPUBox:

```bash
uv run python train.py --epochs 10 --out "$GPU_JOB_OUTPUT_DIR"
python scripts/render.py --batch 32 --output "$OUTPUT_DIR"
CUDA_VISIBLE_DEVICES=0 python experiment.py --save-dir "$GPU_JOB_OUTPUT_DIR"
```

The command is trusted local tooling. Do not paste untrusted shell commands.
