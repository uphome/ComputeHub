# ComputeHub

**One dashboard for your GPUs. One tool for your AI.**

ComputeHub brings NVIDIA GPUs across Linux servers into a local dashboard. Find idle cards, track your training processes and get a notification when a busy GPU frees up. A read-only MCP tool lets Codex check the same data from any project.

> Use `cluster_overview` to find a server with two idle GPUs, each with at least 48 GiB free. List the GPU indices, peak utilization over the last five minutes and sample counts. Recommend a pair without launching a job.

[Download](#download-and-run) · [Build from source](#build-from-source) · [Connect a server](#connect-a-server) · [Watch a GPU](#watch-a-gpu) · [Use with Codex](#use-with-codex) · [简体中文](README.md)

| Version | What you get |
| --- | --- |
| [v0.3.1 release](https://github.com/uphome/ComputeHub/releases/tag/v0.3.1) | Standalone downloads with the cluster dashboard, SSH monitoring, automatic reconnection and read-only MCP. |
| [Build from main](#build-from-source) | Adds GPU power and temperature, tasks grouped by server and GPU alerts. Windows also supports background operation, optional credential storage and desktop notifications. |

![Mock cluster overview with per-GPU power draw and a bell marking a watched GPU](docs/images/overview.png)

*Screenshots show the current main branch with simulated data. The interface uses Chinese labels. Click a server name for details or a GPU index to watch it.*

## Download and run

Choose the v0.3.1 binary for **the computer running the dashboard**. Nothing needs to be installed on the GPU servers.

| Platform | Intel / AMD 64-bit | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-windows-amd64.exe) | [Windows ARM64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-windows-arm64.exe) |
| Linux | [Linux x64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-linux-amd64) | [Linux ARM64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-linux-arm64) |
| macOS | [Intel Mac](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-darwin-amd64) | [Apple silicon](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-darwin-arm64) |

- **Windows** · Save the executable in a permanent location and double-click it. Keep the console open when running v0.3.1.
- **Linux / macOS** · Run `chmod +x ComputeHub-linux-amd64` followed by `./ComputeHub-linux-amd64`. Substitute your downloaded filename in both commands.

The [local dashboard](http://127.0.0.1:8730/) opens automatically. Closing the tab leaves monitoring active. Press `Ctrl+C` in the terminal to stop v0.3.1. The binaries are unsigned. [SHA-256 checksums](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/checksums.txt) are available.

**Try a simulated cluster** by adding `--mock --port 8731` at startup. On Windows, run this from the download directory.

```powershell
.\ComputeHub-windows-amd64.exe --mock --port 8731
```

The [demo](http://127.0.0.1:8731/) skips SSH configuration and makes no remote connections. The demo and live dashboard can run on separate ports.

## Build from source

Use **Go 1.26 or later**. The dashboard, probe and MCP client ship in one executable. No Node.js, database or local GPU is required to run it.

```sh
git clone https://github.com/uphome/ComputeHub.git
cd ComputeHub
```

**Windows · PowerShell**

```powershell
go build -trimpath -ldflags "-H=windowsgui" -o .\bin\ComputeHub.exe ./cmd/computehub
.\bin\ComputeHub.exe
```

**Linux / macOS**

```sh
go build -trimpath -o ./bin/computehub ./cmd/computehub
./bin/computehub
```

The source build includes **服务管理** in the upper right. Use it to restart or stop the local service. Restarting clears in-memory samples, alerts and temporary passwords. Hosts with automatic connection enabled will try to reconnect. Remote jobs keep running. To try the latest demo, append `--mock --port 8731` to the launch command.

## Connect a server

The local computer needs OpenSSH for configuration import and key authentication. Remote hosts need Linux, readable `/proc`, the Python 3.6+ standard library, NVIDIA drivers and either NVML or `nvidia-smi`. No sudo, extra Python packages or persistent remote services are required.

1. Open [Servers](http://127.0.0.1:8730/#servers). Choose **导入 SSH 配置** to import direct hosts from `~/.ssh/config` or **添加服务器** to enter a host, port and username.
2. On your first management action, match the six-digit code with the Windows dialog or foreground terminal. For each new host, connect via SSH in a terminal first and verify the host key fingerprint with the administrator.
3. Select **连接** to use an OpenSSH key, an agent or a username and password. Only direct connections are supported. Jump hosts, keyboard-interactive challenges and MFA are unsupported.
4. In **集群总览**, open a server to inspect GPU memory, utilization and processes. **我的任务** filters processes by the login account on each server. The source build groups them by server. Utilization and memory figures cover the whole GPU.

**Reconnection** starts after the first valid sample. Network failures and timeouts trigger retries after 5, 10, 30 and 60 seconds, then once a minute. Select **停止重连** to cancel. Authentication or host key failures require manual review.

**Automatic connection at startup** is available on main. Use a key or select **记住密码** on Windows to keep the password until sign-out or save it in Windows Credential Manager. Check **启动 ComputeHub 时自动连接**. The settings take effect after the first valid sample. By default passwords stay in session memory. Disconnecting preserves saved settings. **忘记密码** disconnects the host, deletes the saved credential and disables automatic connection.

## Reading a GPU card

Open **atlas-01** in the source build's demo. GPU 2 and GPU 6 appear first because both are idle. GPU 3 also has more than 48 GiB free, but a process is using it. For the request at the top of this page, the right pair is **2 and 6**.

![Mock server details with GPU 2 and 6 idle, GPU 3 shared and two processes on GPU 0](docs/images/node.png)

| State | Meaning |
| --- | --- |
| `free` | No compute job detected, 0% utilization and less than 1 GiB of memory used. |
| `shared` | Does not qualify as `free`, with utilization below 40% and at least 8 GiB free. Ask before sharing. |
| `busy` | Other valid readings. |
| Offline, stale or unknown | Excluded from available capacity. |

Idle describes an observation. ComputeHub cannot see scheduler reservations. Follow local scheduling rules before starting a job.

### Where temperature and power come from

The source build reads sensors through the NVIDIA driver during the existing SSH sampling cycle. It needs no IPMI access, root privileges or additional connections.

| Reading | NVML (preferred) | `nvidia-smi` fallback |
| --- | --- | --- |
| GPU temperature | `nvmlDeviceGetTemperature` in °C | `temperature.gpu` |
| [GPU power](docs/power.md) | `nvmlDeviceGetPowerUsage` in milliwatts, divided by 1,000 | `power.draw` |

Tiles round to whole watts. The detail view shows up to one decimal place. Missing temperature and power readings appear as a dash. **GPU power covers a single card. It cannot establish total server or rack draw.** See the [probe implementation](internal/collector/probe.py).

## Watch a GPU

On main, click the GPU index in the overview or **订阅** on a detail card. A bell marks a watched GPU. Click again to unsubscribe. Watches follow the server ID and GPU index, so review them after hardware or numbering changes. Only watched GPUs and their hosts generate alerts.

| Alert | Trigger |
| --- | --- |
| Available | A busy or shared GPU stays free for at least 10 seconds. Another workload arms the next alert. |
| High temperature | At or above 85 °C for 30 seconds by default. The threshold is adjustable. |
| GPU health | A new uncorrectable ECC error, or 30 seconds without valid data for a watched GPU while its host remains online. |
| Lost monitoring connection | An unexpected outage lasts 15 seconds after a successful connection. Each host alerts once per outage. Manual disconnects are ignored. |

Temperature and ECC readings depend on driver support. A lost connection does not establish that the server powered off.

Windows desktop notifications are on by default. You can close the browser. Keep the computer awake and the local service running. Open **订阅通知** to test or mute notifications and review up to 50 events from the current run. Windows settings may suppress banners. Mock mode and other platforms use the dashboard inbox only.

<details>
<summary>View the simulated inbox with the demo threshold lowered to 60 °C</summary>

![Four watched mock GPUs and a sustained high-temperature alert in the dashboard inbox](docs/images/alerts.png)

</details>

## Use with Codex

One persistent SSH connection per server feeds a shared five-minute cache. MCP queries from multiple projects read the same cache without opening new SSH sessions.

1. Keep the live dashboard running. In **设置 → AI 集成**, select Codex, then **生成配置 → 复制配置**. The generated snippet includes the executable path and port. Cursor and Claude Code JSON configurations are also available.
2. Add the snippet to your user-level `~/.codex/config.toml`. Update an existing `gpu_cluster` entry in place. For manual setup, substitute your executable's absolute path below.
3. Reload MCP or start a new Codex session. Try the request at the top of this page from any project.

```toml
[mcp_servers.gpu_cluster]
command = 'D:\Tools\ComputeHub\bin\ComputeHub.exe'
args = ["--mcp"]
```

For a custom port, match the live dashboard with arguments such as `["--mcp", "--port", "9000"]`.

The only tool, [`cluster_overview`](docs/mcp.md), takes no arguments. It returns host status, CPU, RAM and GPU data including mean utilization, peaks and unique sample counts over one and five minutes. It cannot log in, change connections, reserve cards or run commands. Queries fail if the service is offline, in mock mode or serving stale data.

## Collection and privacy

- **Sampling** · The probe waits three seconds after each NVML sample or twelve seconds with `nvidia-smi`. The dashboard refreshes its local snapshot every second. MCP counts each remote sample once. The server view measures CPU usage, peak probe memory, mean sampling time and traffic for about five minutes after connecting. See the [data model](docs/data-model.md).
- **Storage** · Host profiles live in `ComputeHub/servers.json` under the user configuration directory. The source build stores watches and thresholds in `alerts.json` alongside it. Both files exclude passwords and historical samples. On Windows the folder is `%APPDATA%\ComputeHub`. Save passwords only under a trusted personal account.
- **Access** · The dashboard binds to `127.0.0.1`. Local processes can read monitoring data. Never expose the port publicly. MCP omits account and process names but sends host aliases to the AI client. Desktop notifications can also show aliases. Choose aliases without IP addresses if needed. See [security notes](docs/security.md).

## Development

```sh
go test ./...
go vet ./...
go build ./...
python -I -B -S internal/collector/probe_test.py
node --test web/tasks.test.mjs
```

The last two commands run optional Python probe and frontend task tests. When reporting issues, reproduce them in mock mode when possible. Remove addresses, usernames and credentials from screenshots, logs and configuration snippets.

[Build and test](docs/development.md) · [Architecture](docs/architecture.md) · [HTTP and SSE](docs/api.md) · [Changelog](CHANGELOG.md) · [MIT License](LICENSE)
