import {Events} from "@wailsio/runtime";
import {Terminal} from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import {AppService} from "../bindings/systemtracker";

type ServiceView = {
    id: string;
    name: string;
    group: string;
    kind: string;
    cwd: string;
    host?: string;
    status: string;
    status_text: string;
    status_output: string;
    has_logs: boolean;
    can_start: boolean;
    can_stop: boolean;
    can_restart: boolean;
    commands: ServiceCommand[];
};

type ServiceCommand = {
    id: string;
    label: string;
    run: string;
};

type ExecResult = {
    output: string;
    command: string;
    exit_code: number;
    duration_ms: number;
};

type LogEvent = {
    service_id: string;
    stream_id: string;
    error?: string;
    done: boolean;
    line: {
        time: string;
        text: string;
        level: string;
        badge: string;
        progress: number;
    };
};

type TerminalEvent = {
    session_id: string;
    service_id: string;
    data?: string;
    error?: string;
    closed: boolean;
};

type GPUJob = {
    id: string;
    name: string;
    project: string;
    local_path: string;
    remote_path: string;
    output_path: string;
    local_output_path: string;
    command: string;
    session: string;
    status: string;
    exit_code: string;
    created_at: string;
    started_at: string;
    finished_at: string;
    log_tail: string;
    last_error: string;
};

type GPUStatus = {
    online: boolean;
    host: string;
    checked_at: string;
    error: string;
    cpu_count: number;
    cpu_free: number;
    mem_total_mb: number;
    mem_used_mb: number;
    mem_free_mb: number;
    load_average: string;
    uptime: string;
    gpus: Array<{
        name: string;
        memory_mb: number;
        used_mb: number;
        free_mb: number;
        utilization: number;
        temperature: number;
        power_w: string;
    }>;
    tmux_sessions: string[];
    running_jobs: number;
    known_jobs: number;
};

const serviceTitle = must<HTMLHeadingElement>("service-title");
const servicesView = must<HTMLElement>("services-view");
const gpuView = must<HTMLElement>("gpu-view");
const tabServices = must<HTMLButtonElement>("tab-services");
const tabGPU = must<HTMLButtonElement>("tab-gpu");
const serviceList = must<HTMLDivElement>("service-list");
const serviceCount = must<HTMLSpanElement>("service-count");
const servicesDir = must<HTMLSpanElement>("services-dir");
const selectedMeta = must<HTMLDivElement>("selected-meta");
const statusPill = must<HTMLSpanElement>("status-pill");
const logView = must<HTMLDivElement>("log-view");
const commandOutput = must<HTMLPreElement>("command-output");
const customCommands = must<HTMLDivElement>("custom-commands");
const logSearch = must<HTMLInputElement>("log-search");
const refreshButton = must<HTMLButtonElement>("refresh");
const pauseButton = must<HTMLButtonElement>("pause-logs");
const clearButton = must<HTMLButtonElement>("clear-logs");
const startButton = must<HTMLButtonElement>("start");
const stopButton = must<HTMLButtonElement>("stop");
const restartButton = must<HTMLButtonElement>("restart");
const installButton = must<HTMLButtonElement>("install");
const statusButton = must<HTMLButtonElement>("status");
const deleteButton = must<HTMLButtonElement>("delete-service");
const terminalOpenButton = must<HTMLButtonElement>("terminal-open");
const terminalCloseButton = must<HTMLButtonElement>("terminal-close");
const terminalHost = must<HTMLDivElement>("terminal");
const gpuOnline = must<HTMLSpanElement>("gpu-online");
const gpuName = must<HTMLElement>("gpu-name");
const gpuVram = must<HTMLElement>("gpu-vram");
const gpuUtil = must<HTMLElement>("gpu-util");
const gpuCPU = must<HTMLElement>("gpu-cpu");
const gpuRAM = must<HTMLElement>("gpu-ram");
const gpuLoad = must<HTMLElement>("gpu-load");
const gpuStatusDetail = must<HTMLPreElement>("gpu-status-detail");
const gpuCreateButton = must<HTMLButtonElement>("gpu-create");
const gpuRefreshButton = must<HTMLButtonElement>("gpu-refresh");
const gpuStopButton = must<HTMLButtonElement>("gpu-stop");
const gpuOutputOpenButton = must<HTMLButtonElement>("gpu-output-open");
const gpuJobName = must<HTMLInputElement>("gpu-job-name");
const gpuJobPath = must<HTMLInputElement>("gpu-job-path");
const gpuJobProject = must<HTMLInputElement>("gpu-job-project");
const gpuJobCommand = must<HTMLTextAreaElement>("gpu-job-command");
const gpuJobsHost = must<HTMLDivElement>("gpu-jobs");
const gpuLogTitle = must<HTMLElement>("gpu-log-title");
const gpuOutputPath = must<HTMLElement>("gpu-output-path");
const gpuLog = must<HTMLPreElement>("gpu-log");

let services: ServiceView[] = [];
let gpuJobs: GPUJob[] = [];
let selectedID = "";
let selectedGPUJobID = "";
let activeTab: "services" | "gpu" = "services";
let logStreamID = "";
let logsPaused = false;
let terminalSessionID = "";

const terminal = new Terminal({
    cursorBlink: true,
    convertEol: true,
    fontFamily: "JetBrains Mono, SFMono-Regular, Menlo, Consolas, monospace",
    fontSize: 13,
    theme: {
        background: "#111111",
        foreground: "#f9f4d8",
        cursor: "#ff4fd8",
        black: "#111111",
        red: "#ff3b30",
        green: "#00d084",
        yellow: "#ffe45c",
        blue: "#41c7ff",
        magenta: "#ff4fd8",
        cyan: "#00f5d4",
        white: "#fff7df",
        brightBlack: "#4f4f4f",
        brightRed: "#ff6f61",
        brightGreen: "#53ffa2",
        brightYellow: "#fff176",
        brightBlue: "#75d7ff",
        brightMagenta: "#ff83e6",
        brightCyan: "#6fffe9",
        brightWhite: "#ffffff",
    },
});

terminal.open(terminalHost);
terminal.writeln("SystemTracker terminal idle.");
terminal.onData((data) => {
    if (terminalSessionID) {
        void AppService.WriteTerminal(terminalSessionID, data).catch(showError);
    }
});

refreshButton.addEventListener("click", () => {
    if (activeTab === "gpu") {
        void refreshGPUWorkspace();
    } else {
        void loadServices();
    }
});
tabServices.addEventListener("click", () => void setTab("services"));
tabGPU.addEventListener("click", () => void setTab("gpu"));
pauseButton.addEventListener("click", () => {
    logsPaused = !logsPaused;
    pauseButton.textContent = logsPaused ? "Resume" : "Pause";
});
clearButton.addEventListener("click", () => {
    logView.replaceChildren();
});
logSearch.addEventListener("input", applyLogFilter);
startButton.addEventListener("click", () => void runAction("start"));
stopButton.addEventListener("click", () => void runAction("stop"));
restartButton.addEventListener("click", () => void runAction("restart"));
installButton.addEventListener("click", () => void runInstall());
statusButton.addEventListener("click", () => void runAction("status"));
deleteButton.addEventListener("click", () => void deleteSelected());
terminalOpenButton.addEventListener("click", () => void openTerminal());
terminalCloseButton.addEventListener("click", () => void closeTerminal());
gpuCreateButton.addEventListener("click", () => void createGPUJob());
gpuRefreshButton.addEventListener("click", () => void refreshGPUWorkspace());
gpuStopButton.addEventListener("click", () => void stopGPUJob());
gpuOutputOpenButton.addEventListener("click", () => void openGPUOutput());

Events.On("service:log", (event) => {
    const payload = event.data as LogEvent;
    if (!payload || payload.stream_id !== logStreamID || logsPaused) {
        return;
    }
    if (payload.error) {
        appendLog({time: now(), badge: "ERR", level: "error", text: payload.error, progress: -1});
        return;
    }
    if (!payload.done && payload.line) {
        appendLog(payload.line);
    }
});

Events.On("service:status", (event) => {
    const payload = event.data as { service_id: string; status: string; text: string };
    const match = services.find((service) => service.id === payload.service_id);
    if (match) {
        match.status = payload.status;
        match.status_text = payload.text;
        renderServices();
        if (payload.service_id === selectedID) {
            renderSelected();
        }
    }
});

Events.On("terminal:output", (event) => {
    const payload = event.data as TerminalEvent;
    if (!payload || payload.session_id !== terminalSessionID) {
        return;
    }
    if (payload.data) {
        terminal.write(payload.data);
    }
    if (payload.error && !payload.closed) {
        terminal.writeln(`\r\n${payload.error}`);
    }
    if (payload.closed) {
        terminal.writeln("\r\n[terminal closed]");
        terminalSessionID = "";
    }
});

void bootstrap();

async function bootstrap(): Promise<void> {
    const info = await AppService.AppInfo();
    servicesDir.textContent = info.services_dir;
    gpuJobPath.value = localStorage.getItem("systemtracker:lastGpuJobPath") ?? "";
    await loadServices();
    await loadGPUJobs(false);
    void loadGPUStatus();
    window.setInterval(() => {
        if (activeTab === "gpu") {
            void refreshGPUWorkspace();
        }
    }, 10000);
}

async function setTab(tab: "services" | "gpu"): Promise<void> {
    activeTab = tab;
    servicesView.hidden = tab !== "services";
    gpuView.hidden = tab !== "gpu";
    tabServices.classList.toggle("is-active", tab === "services");
    tabGPU.classList.toggle("is-active", tab === "gpu");
    if (tab === "gpu") {
        serviceTitle.textContent = "GPU JOBS";
        selectedMeta.textContent = "Queue and monitor GPUBox tmux jobs";
        await closeTerminal();
        if (logStreamID) {
            await AppService.StopLogStream(logStreamID).catch(() => undefined);
            logStreamID = "";
        }
        await refreshGPUWorkspace();
    } else {
        renderSelected();
        await startLogStream();
    }
}

async function loadServices(): Promise<void> {
    try {
        services = await AppService.ListServices() as ServiceView[];
        if (!selectedID && services.length > 0) {
            selectedID = services[0].id;
        }
        if (selectedID && !services.some((service) => service.id === selectedID)) {
            selectedID = services[0]?.id ?? "";
        }
        renderServices();
        renderSelected();
        await startLogStream();
    } catch (error) {
        showError(error);
    }
}

function renderServices(): void {
    serviceCount.textContent = String(services.length);
    serviceList.replaceChildren();
    const groups = new Map<string, ServiceView[]>();
    for (const service of services) {
        const group = service.group || "Ungrouped";
        const current = groups.get(group) ?? [];
        current.push(service);
        groups.set(group, current);
    }

    for (const [group, groupServices] of groups.entries()) {
        const groupEl = document.createElement("section");
        groupEl.className = "service-group";
        const heading = document.createElement("div");
        heading.className = "group-heading";
        heading.textContent = group;
        groupEl.append(heading);

        for (const service of groupServices) {
            const row = document.createElement("button");
            row.className = `service-row ${service.id === selectedID ? "is-selected" : ""}`;
            row.addEventListener("click", () => void selectService(service.id));
            row.innerHTML = `
                <span>
                    <strong>${escapeHTML(service.name)}</strong>
                    <small>${escapeHTML(service.kind)}${service.host ? " / " + escapeHTML(service.host) : ""}</small>
                </span>
                <span class="status status-${escapeHTML(service.status)}">${escapeHTML(service.status)}</span>
            `;
            groupEl.append(row);
        }
        serviceList.append(groupEl);
    }
}

async function refreshGPUWorkspace(): Promise<void> {
    await Promise.all([loadGPUStatus(), loadGPUJobs(true)]);
}

async function loadGPUStatus(): Promise<void> {
    try {
        const status = await AppService.GetGPUStatus() as GPUStatus;
        renderGPUStatus(status);
    } catch (error) {
        gpuOnline.textContent = "offline";
        gpuOnline.className = "status status-failed";
        gpuStatusDetail.textContent = String(error);
    }
}

async function loadGPUJobs(refresh: boolean): Promise<void> {
    try {
        gpuJobs = (refresh ? await AppService.RefreshGPUJobs() : await AppService.ListGPUJobs()) as GPUJob[];
        if (!selectedGPUJobID && gpuJobs.length > 0) {
            selectedGPUJobID = gpuJobs[0].id;
        }
        renderGPUJobs();
    } catch (error) {
        gpuLog.textContent = String(error);
    }
}

function renderGPUStatus(status: GPUStatus): void {
    gpuOnline.textContent = status.online ? "online" : "offline";
    gpuOnline.className = `status ${status.online ? "status-running" : "status-failed"}`;
    const primary = status.gpus[0];
    gpuName.textContent = primary?.name ?? "offline";
    gpuVram.textContent = primary ? `${primary.free_mb}/${primary.memory_mb} MB free` : "-";
    gpuUtil.textContent = primary ? `${primary.utilization}% / ${primary.temperature}C` : "-";
    gpuCPU.textContent = status.cpu_count ? `${status.cpu_free}/${status.cpu_count} free` : "-";
    gpuRAM.textContent = status.mem_total_mb ? `${status.mem_free_mb}/${status.mem_total_mb} MB` : "-";
    gpuLoad.textContent = status.load_average || "-";
    gpuStatusDetail.textContent = status.online
        ? [
            `host=${status.host}`,
            `uptime=${status.uptime || "unknown"}`,
            `running_jobs=${status.running_jobs} known_jobs=${status.known_jobs}`,
            `tmux=${status.tmux_sessions.length ? status.tmux_sessions.join(", ") : "none"}`,
            primary ? `power=${primary.power_w}W used_vram=${primary.used_mb}MB` : "gpu=none",
        ].join("\n")
        : `offline: ${status.error || "GPUBox is not reachable"}`;
}

function renderGPUJobs(): void {
    gpuJobsHost.replaceChildren();
    if (gpuJobs.length === 0) {
        const empty = document.createElement("div");
        empty.className = "gpu-empty";
        empty.textContent = "No GPU jobs yet.";
        gpuJobsHost.append(empty);
        return;
    }
    for (const job of gpuJobs) {
        const row = document.createElement("button");
        row.className = `gpu-job-row ${job.id === selectedGPUJobID ? "is-selected" : ""}`;
        row.addEventListener("click", () => void selectGPUJob(job.id));
        row.innerHTML = `
            <span>
                <strong>${escapeHTML(job.name)}</strong>
                <small>${escapeHTML(job.project)} / ${escapeHTML(job.session)}</small>
            </span>
            <span class="status status-${statusClass(job.status)}">${escapeHTML(job.status)}</span>
        `;
        gpuJobsHost.append(row);
    }
    renderSelectedGPUJob();
}

async function selectGPUJob(id: string): Promise<void> {
    selectedGPUJobID = id;
    renderGPUJobs();
    const job = selectedGPUJob();
    if (!job) {
        return;
    }
    try {
        gpuLog.textContent = await AppService.GetGPUJobLog(job.id, 220) as string || job.log_tail || "(no log yet)";
    } catch {
        gpuLog.textContent = job.log_tail || job.last_error || "(log unavailable)";
    }
}

function renderSelectedGPUJob(): void {
    const job = selectedGPUJob();
    if (!job) {
        gpuLogTitle.textContent = "Job Output";
        gpuStopButton.disabled = true;
        gpuOutputOpenButton.disabled = true;
        gpuOutputPath.textContent = "Select a job to see its output folder.";
        return;
    }
    gpuLogTitle.textContent = `${job.name} / ${job.status}`;
    gpuStopButton.disabled = job.status !== "running";
    gpuOutputOpenButton.disabled = !job.local_output_path;
    gpuOutputPath.textContent = job.local_output_path
        ? `local: ${job.local_output_path}\nremote: ${job.output_path || "(unknown)"}`
        : "No output path recorded for this job.";
    gpuLog.textContent = job.log_tail || job.last_error || "(select Refresh to fetch remote output)";
}

async function createGPUJob(): Promise<void> {
    const request = {
        name: gpuJobName.value.trim(),
        local_path: gpuJobPath.value.trim(),
        project: gpuJobProject.value.trim(),
        command: gpuJobCommand.value.trim(),
    };
    if (!request.command) {
        gpuLog.textContent = "Command is required.";
        return;
    }
    localStorage.setItem("systemtracker:lastGpuJobPath", request.local_path);
    gpuLog.textContent = "Syncing project and starting GPU job...";
    try {
        const job = await AppService.CreateGPUJob(request) as GPUJob;
        selectedGPUJobID = job.id;
        gpuJobCommand.value = "";
        await refreshGPUWorkspace();
        await selectGPUJob(job.id);
    } catch (error) {
        gpuLog.textContent = String(error);
    }
}

async function stopGPUJob(): Promise<void> {
    const job = selectedGPUJob();
    if (!job) {
        return;
    }
    try {
        await AppService.StopGPUJob(job.id);
        await refreshGPUWorkspace();
    } catch (error) {
        gpuLog.textContent = String(error);
    }
}

async function openGPUOutput(): Promise<void> {
    const job = selectedGPUJob();
    if (!job) {
        return;
    }
    try {
        await AppService.OpenGPUJobOutput(job.id);
    } catch (error) {
        gpuLog.textContent = String(error);
    }
}

async function selectService(id: string): Promise<void> {
    selectedID = id;
    await closeTerminal();
    renderServices();
    renderSelected();
    logView.replaceChildren();
    await startLogStream();
}

function renderSelected(): void {
    const service = selectedService();
    if (!service) {
        serviceTitle.textContent = "Service HUD";
        selectedMeta.textContent = "Select a service";
        statusPill.textContent = "unknown";
        statusPill.className = "status status-unknown";
        customCommands.replaceChildren();
        return;
    }

    serviceTitle.textContent = service.name;
    selectedMeta.textContent = `${service.group} / ${service.kind}${service.host ? " / " + service.host : ""} / ${service.cwd || "no cwd"}`;
    statusPill.textContent = service.status;
    statusPill.className = `status status-${service.status}`;
    startButton.disabled = !service.can_start;
    stopButton.disabled = !service.can_stop;
    restartButton.disabled = !service.can_restart;
    installButton.disabled = !service.commands.some((command) => command.id === "install");

    customCommands.replaceChildren();
    for (const command of service.commands) {
        const button = document.createElement("button");
        button.className = "button command-button";
        button.textContent = command.label;
        button.title = command.run;
        button.addEventListener("click", () => void runCustomCommand(command.id));
        customCommands.append(button);
    }
}

async function startLogStream(): Promise<void> {
    if (logStreamID) {
        await AppService.StopLogStream(logStreamID).catch(() => undefined);
        logStreamID = "";
    }
    const service = selectedService();
    if (!service?.has_logs) {
        appendLog({time: now(), badge: "LOG", level: "info", text: "No log stream configured.", progress: -1});
        return;
    }
    try {
        logStreamID = await AppService.StreamLogs(service.id);
    } catch (error) {
        showError(error);
    }
}

async function runAction(action: "start" | "stop" | "restart" | "status"): Promise<void> {
    const service = selectedService();
    if (!service) {
        return;
    }
    commandOutput.textContent = `Running ${action}...`;
    try {
        let result: ExecResult;
        if (action === "start") {
            result = await AppService.StartService(service.id) as ExecResult;
        } else if (action === "stop") {
            result = await AppService.StopService(service.id) as ExecResult;
        } else if (action === "restart") {
            result = await AppService.RestartService(service.id) as ExecResult;
        } else {
            result = await AppService.RunStatus(service.id) as ExecResult;
        }
        showCommandResult(result);
        await loadServices();
    } catch (error) {
        showError(error);
    }
}

async function runCustomCommand(commandID: string): Promise<void> {
    const service = selectedService();
    if (!service) {
        return;
    }
    commandOutput.textContent = "Running command...";
    try {
        const result = await AppService.RunCommand(service.id, commandID) as ExecResult;
        showCommandResult(result);
    } catch (error) {
        showError(error);
    }
}

async function runInstall(): Promise<void> {
    const service = selectedService();
    if (!service || !service.commands.some((command) => command.id === "install")) {
        return;
    }
    await runCustomCommand("install");
}

async function openTerminal(): Promise<void> {
    const service = selectedService();
    if (!service || terminalSessionID) {
        return;
    }
    terminal.clear();
    terminal.writeln(`Opening ${service.name} terminal...`);
    try {
        terminalSessionID = await AppService.OpenTerminal(service.id);
        await AppService.ResizeTerminal(terminalSessionID, 100, 26);
    } catch (error) {
        showError(error);
    }
}

async function closeTerminal(): Promise<void> {
    if (!terminalSessionID) {
        return;
    }
    const id = terminalSessionID;
    terminalSessionID = "";
    await AppService.CloseTerminal(id).catch(() => undefined);
}

async function deleteSelected(): Promise<void> {
    const service = selectedService();
    if (!service) {
        return;
    }
    const confirmed = window.confirm(`Delete manifest for ${service.name}?`);
    if (!confirmed) {
        return;
    }
    try {
        await AppService.DeleteService(service.id);
        selectedID = "";
        await loadServices();
    } catch (error) {
        showError(error);
    }
}

function appendLog(line: { time: string; badge: string; level: string; text: string; progress: number }): void {
    const row = document.createElement("div");
    row.className = `log-line log-${line.level}`;
    row.dataset.text = line.text.toLowerCase();
    const progress = line.progress >= 0 ? `<span class="progress">${line.progress.toFixed(1)}%</span>` : "";
    row.innerHTML = `
        <span class="log-time">${escapeHTML(line.time)}</span>
        <span class="log-badge">${escapeHTML(line.badge)}</span>
        <span class="log-text">${escapeHTML(line.text)}</span>
        ${progress}
    `;
    logView.append(row);
    if (logView.children.length > 1200) {
        logView.firstElementChild?.remove();
    }
    applyLogFilter();
    logView.scrollTop = logView.scrollHeight;
}

function applyLogFilter(): void {
    const needle = logSearch.value.trim().toLowerCase();
    for (const child of Array.from(logView.children)) {
        const el = child as HTMLElement;
        el.hidden = needle !== "" && !(el.dataset.text ?? "").includes(needle);
    }
}

function showCommandResult(result: ExecResult): void {
    commandOutput.textContent = [
        `$ ${result.command}`,
        `exit=${result.exit_code} duration=${result.duration_ms}ms`,
        "",
        result.output || "(no output)",
    ].join("\n");
}

function showError(error: unknown): void {
    const message = error instanceof Error ? error.message : String(error);
    commandOutput.textContent = message;
    appendLog({time: now(), badge: "ERR", level: "error", text: message, progress: -1});
}

function selectedService(): ServiceView | undefined {
    return services.find((service) => service.id === selectedID);
}

function selectedGPUJob(): GPUJob | undefined {
    return gpuJobs.find((job) => job.id === selectedGPUJobID);
}

function statusClass(status: string): string {
    if (status === "done") {
        return "running";
    }
    if (status === "failed") {
        return "failed";
    }
    if (status === "stopped") {
        return "stopped";
    }
    return status || "unknown";
}

function must<T extends HTMLElement>(id: string): T {
    const element = document.getElementById(id);
    if (!element) {
        throw new Error(`Missing #${id}`);
    }
    return element as T;
}

function now(): string {
    return new Date().toLocaleTimeString("en-US", {hour12: false});
}

function escapeHTML(value: string): string {
    return value.replace(/[&<>"']/g, (char) => {
        const replacements: Record<string, string> = {
            "&": "&amp;",
            "<": "&lt;",
            ">": "&gt;",
            '"': "&quot;",
            "'": "&#39;",
        };
        return replacements[char];
    });
}
