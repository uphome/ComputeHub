# ComputeHub

**One dashboard for your GPUs. One tool for your AI.**

ComputeHub monitors NVIDIA GPUs across Linux servers over SSH. Check utilization and available memory in a local dashboard, or ask Codex to find a GPU from any project using one read-only MCP tool.

Each GPU tile shows its power draw in watts. Hover or open the server for the detailed reading. Missing readings appear as a dash. No elevated privileges are needed for power collection.

> Find two idle GPUs on the same server with at least 48 GiB free on each. Prefer low utilization over the past five minutes. Give me the host and GPU indices.

The dashboard and all MCP clients share five minutes of samples in memory. Each server needs just one SSH connection, even when several projects query it at once.

[Quick start](#quick-start) · [Connect a server](#connect-a-server) · [Use with Codex](#use-with-codex) · [Privacy](#collection-and-privacy) · [MIT License](LICENSE) · [简体中文](README.md)

![Mock dashboard showing GPU placement, cluster trends and idle cards across six servers](docs/images/overview.png)

*The dashboard currently uses Chinese labels. Both screenshots show the built-in demo.*

## Quick start

Download the binary for **the computer running the dashboard** from the [latest release](https://github.com/uphome/ComputeHub/releases/latest). GPU servers do not need this binary.

| Platform | Intel / AMD 64-bit | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-windows-amd64.exe) | [Windows ARM64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-windows-arm64.exe) |
| Linux | [Linux x64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-linux-amd64) | [Linux ARM64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-linux-arm64) |
| macOS | [Intel Mac](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-darwin-amd64) | [Apple silicon](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-darwin-arm64) |

- **Windows** · Save the file in a permanent location and double-click it. Current Windows builds run in the background. Use **服务管理** in the dashboard to stop or restart the service. Older releases such as v0.3.1 still use a console and support `Ctrl+C`.
- **Linux / macOS** · Run `chmod +x ComputeHub-linux-amd64` followed by `./ComputeHub-linux-amd64`, substituting the downloaded filename in both commands.

The [dashboard](http://127.0.0.1:8730/) opens automatically. [Connect a server](#connect-a-server) or run with `--mock --port 8731` to explore the demo. Starting again on the same port in the same mode reopens the existing dashboard. Use `--no-open` to suppress browser launch. [SHA-256 checksums](https://github.com/uphome/ComputeHub/releases/latest/download/checksums.txt) are provided. These builds are unsigned.

## Build from source

```sh
git clone https://github.com/uphome/ComputeHub.git
cd ComputeHub
```

From the repository root, build with **Go 1.26 or later**. The dashboard, probe and MCP client ship in one binary. You can run the demo without Node.js, a database, SSH access or a local GPU.

**Windows · PowerShell**

```powershell
go build -trimpath -ldflags "-H=windowsgui" -o .\bin\ComputeHub.exe ./cmd/computehub
.\bin\ComputeHub.exe --mock --port 8731
```

**Linux / macOS**

```sh
go build -trimpath -o ./bin/computehub ./cmd/computehub
./bin/computehub --mock --port 8731
```

Open the [demo](http://127.0.0.1:8731/) and select **atlas-01**. GPU 2 and GPU 6 appear first because both are idle. GPU 3 also has more than 48 GiB available, but a job is already running on it.

![Mock node details with two idle GPUs, one shared GPU and five busy GPUs](docs/images/node.png)

Mock mode skips SSH configuration and makes no remote connections. Press `Ctrl+C` to exit or keep the demo running on port 8731 alongside the live dashboard.

## Connect a server

The local machine needs OpenSSH for config import and key authentication. Remote hosts need Linux, readable `/proc`, the Python 3.6+ standard library, NVIDIA drivers and either NVML or `nvidia-smi`. No pip packages, sudo access or persistent remote services are required.

1. Start the downloaded binary or your local build. Open [Servers](http://127.0.0.1:8730/#servers) using the exact loopback address in the link.
2. Select **导入 SSH 配置** to import direct hosts from `~/.ssh/config` or **添加服务器** to enter a host, port and username. The first management action requires matching a six-digit code with a Windows dialog or the foreground terminal.
3. For a new host, connect with SSH in a terminal and verify the host key fingerprint with the administrator. Click **连接** to use OpenSSH keys or an agent, or enter your SSH username and password.
4. Select **集群总览** for the cluster view. Open a node for per-GPU details or select **我的任务** to see processes matching the account used on each server.

Only direct connections are supported. Jump hosts, keyboard-interactive challenges and MFA are not supported. Closing the tab leaves collection running. Select **断开** to disconnect one host.

To reconnect after an update on Windows, go to **服务器 → 连接**, choose **记住密码 → 在此电脑上（Windows 凭据管理器）** and check **启动 ComputeHub 时自动连接**. Settings take effect after the first valid sample. Choose **直到注销 Windows** to retain the password only until Windows sign-out. SSH keys also support automatic startup. Disconnect keeps saved settings. **忘记密码** disconnects and deletes one saved login. **清除全部密码** clears saved passwords for the current server list. Only save on a trusted personal computer. Other programs running as the same Windows user may access stored credentials.

Open **服务管理** in the top right to restart (**重启服务**) or stop (**关闭服务**) the local dashboard. Restart reuses the same port and refreshes the page. Both actions clear session passwords and history. Profiles and remote workloads are unaffected. Only opted-in profiles reconnect on launch. A demo controls only itself.

After the first valid sample, network failures and timeouts trigger retries after 5, 10, 30 and 60 seconds, then once per minute. Use **停止重连** to cancel. Authentication and host key failures stop retries. Stale readings are excluded from available capacity.

## Watch a GPU

In the source build, click a GPU index in the overview or **订阅** on its detail card. Click again to unsubscribe. Watches follow the server ID and GPU index. Check them after hardware changes. The first management action requires local approval.

- A busy or shared GPU must stay free for at least 10 seconds. A new workload arms the next alert.
- A GPU reaching 85 °C for 30 seconds, a new uncorrectable ECC error or a missing GPU for 30 seconds on an online node triggers a health alert. Driver support varies.
- Only watched hosts generate connection alerts, once per unexpected outage lasting at least 15 seconds. A lost SSH connection does not confirm a power failure.

Open **订阅通知** to change the temperature threshold, test or mute Windows desktop notifications and review the last 50 events since startup. The browser can be closed. Keep the computer awake and ComputeHub running. Windows notification settings can suppress banners. Mock mode and other platforms use the in-app inbox only. The v0.3.1 binary predates this feature.

## Use with Codex

In the live dashboard, open **设置 → AI 集成**, select Codex, then choose **生成配置** and **复制配置**. The snippet includes the actual executable path and port. JSON snippets for Cursor and Claude Code are also available.

Keep the live dashboard running. Add the following section to your user-level `~/.codex/config.toml`, replacing `command` with the **absolute path** to your binary. Update the existing entry if you already use that name.

```toml
[mcp_servers.gpu_cluster]
command = 'D:\Tools\ComputeHub\bin\ComputeHub.exe'
args = ["--mcp"]
```

Reload MCP or start a new Codex session. Try asking from any project.

> Call `cluster_overview`. Find hosts with at least two `free` GPUs, each with 49152 MiB or more available. Report card indices, peak utilization and sample counts over the last five minutes. Flag incomplete history and only recommend candidates.

The only MCP tool is `cluster_overview`. It takes no arguments and returns host status, CPU and memory usage, and per-card metrics including mean utilization, peak utilization and distinct sample counts over 60 and 300 seconds. It cannot sign in, manage connections, reserve cards or run commands. If the dashboard is unavailable, in mock mode or serving a stale snapshot, the tool reports an error without starting SSH.

## Interpreting GPU states

| State | Meaning |
| --- | --- |
| `free` | No detected compute process, 0% utilization and less than 1 GiB in use. Check idle duration and recent peaks as well. |
| `shared` | Fails the idle check but has less than 40% utilization and at least 8 GiB free. Ask for permission before sharing. |
| `busy` | Other valid readings. |
| Offline, stale or unknown | Excluded from available capacity. |

**Observed idle time does not guarantee availability.** ComputeHub cannot see scheduler reservations. Follow local scheduling rules before starting a job.

## Collection and privacy

- **Sampling.** The probe waits three seconds after each NVML sample, or twelve seconds when using the `nvidia-smi` fallback. The dashboard refreshes the local snapshot each second. Trend calculations in MCP count each remote sample once.
- **Overhead.** The server view measures single-core CPU usage, peak probe RSS, mean collection time and application bytes per second for about five minutes after each connection. The last reading remains visible as GPU sampling continues.
- **Storage.** Host profiles live under `ComputeHub/servers.json` in the user configuration directory, at `%APPDATA%\ComputeHub\servers.json` on Windows. SSH passwords stay in memory by default. Optional Windows storage uses Credential Manager. No password is written to the profile file. Snapshot history stays in memory.
- **Access.** Run only on a trusted personal machine. The service binds to `127.0.0.1` and local processes can read monitoring data. Do not expose the port publicly. MCP omits account and process names, but the AI client receives host aliases. Choose aliases that do not reveal private addresses.

## Development

```sh
go test ./...
go vet ./...
go build ./...
python -I -B -S internal/collector/probe_test.py
```

The last command runs optional probe tests without a GPU. When reporting an issue, reproduce it in mock mode if possible. Remove addresses, usernames and credentials from logs, screenshots and configuration snippets.

Further documentation in Chinese · [Build and test](docs/development.md) · [Architecture](docs/architecture.md) · [MCP](docs/mcp.md) · [HTTP and SSE](docs/api.md) · [Security](docs/security.md) · [Changelog](CHANGELOG.md)

## License

ComputeHub is licensed under the [MIT License](LICENSE). Copyright © 2026 uphome.
