# ComputeHub

**One dashboard for your GPUs. One tool for your AI.**<br>
一个看板掌握所有 GPU，一个工具让 AI 感知算力。

ComputeHub 把多台 Linux 服务器的 NVIDIA GPU 汇总到本机。你可以在同一页找空闲卡、看自己的训练进程、订阅正在被占用的卡，也可以在任意项目里让 Codex 通过只读 MCP 查询。

> 调用 `cluster_overview`，帮我找一台有两张空闲 GPU 的服务器，每张至少剩 48 GiB 显存。列出卡号、过去 5 分钟的利用率峰值和样本数。只给建议，不启动任务。

[下载](#下载运行) · [从源码构建](#从源码构建) · [连接服务器](#连接服务器) · [订阅 GPU](#订阅-gpu) · [接入 Codex](#接入-codex) · [English](README.en.md)

| 选择版本 | 功能范围 |
| --- | --- |
| [v0.3.1 发布版](https://github.com/uphome/ComputeHub/releases/tag/v0.3.1) | 下载即用，查看集群、通过 SSH 采集、断线重连、接入只读 MCP。 |
| [main 源码版](#从源码构建) | 查看单卡功率、温度和按服务器分组的任务，订阅空闲与异常提醒。Windows 还支持后台运行、记住密码和桌面通知。 |

![集群总览。每行对应一台模拟服务器，GPU 编号下显示单卡功率，铃铛标出已订阅的卡](docs/images/overview.png)

*本文截图均来自 main 源码版的模拟数据。点击服务器名看详情，点击卡号订阅。*

## 下载运行

按**运行看板的电脑**选择 v0.3.1。GPU 服务器上无需安装 ComputeHub。

| 系统 | Intel / AMD 64 位 | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-windows-amd64.exe) | [Windows ARM64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-windows-arm64.exe) |
| Linux | [Linux x64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-linux-amd64) | [Linux ARM64](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-linux-arm64) |
| macOS | [Intel Mac](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-darwin-amd64) | [Apple 芯片](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/ComputeHub-darwin-arm64) |

- **Windows**　把文件放在固定目录，双击运行。v0.3.1 需要保留终端窗口。
- **Linux / macOS**　在下载目录运行 `chmod +x ComputeHub-linux-amd64`，再运行 `./ComputeHub-linux-amd64`。两处都换成实际下载的文件名。

启动后会打开[本机看板](http://127.0.0.1:8730/)。关闭标签页不会停止采集。v0.3.1 在终端按 `Ctrl+C` 停止。下载文件未做平台代码签名，可核对 [SHA-256 校验清单](https://github.com/uphome/ComputeHub/releases/download/v0.3.1/checksums.txt)。

**先试用模拟集群**　启动时加上 `--mock --port 8731`，例如在 Windows 下载目录执行以下命令。

```powershell
.\ComputeHub-windows-amd64.exe --mock --port 8731
```

[演示看板](http://127.0.0.1:8731/) 不读取 SSH 配置，也不连接服务器。真实模式和演示模式可以分别运行在不同端口。

## 从源码构建

需要 **Go 1.26 或更高版本**。网页、采集器和 MCP 客户端打包在一个可执行文件里，无需 Node.js、数据库或本机 GPU。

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

源码版可在右上角 **服务管理** 中重启或关闭本机服务。重启会清空内存中的采样历史、通知记录和临时密码。已设置自动连接的节点会尝试恢复监控，服务器上运行的任务不受影响。若要试用新版界面，给上面的启动命令加上 `--mock --port 8731`。

## 连接服务器

本机导入配置或用密钥登录需要 OpenSSH。远端需要 Linux、可读的 `/proc`、Python 3.6+ 标准库、NVIDIA 驱动，以及 NVML 或 `nvidia-smi`。无需 sudo、额外 Python 包或远端常驻服务。

1. 打开[服务器页](http://127.0.0.1:8730/#servers)，点 **导入 SSH 配置**，从 `~/.ssh/config` 勾选直连节点。也可点 **添加服务器**，手填地址、端口和用户名。
2. 首次管理时，核对网页与 Windows 弹窗或启动终端里的六位编号。新主机请先在终端用 SSH 连接，向管理员核对主机密钥指纹后再接受。
3. 点 **连接**，选择本机 OpenSSH 密钥、代理或账号密码。仅支持直连，暂不支持跳板机、交互式挑战和二次验证。
4. 在 **集群总览** 点服务器名，查看每张卡的显存、利用率和计算进程。**我的任务** 按每台服务器的登录账号筛选。源码版可按服务器折叠分组，利用率和显存均为整卡读数。

**断线重连**　默认开启。首次采样成功后，网络中断或采集超时会依次等待 5、10、30、60 秒重试，之后每分钟一次。可在服务器页停止重连。认证失败或主机密钥校验失败时，需核对后手动连接。

**启动时自动连接 · 源码版**　使用 SSH 密钥，或在 Windows 的 **连接 → 记住密码** 中选择「直到注销 Windows」或「在此电脑上（Windows 凭据管理器）」，再勾选 **启动 ComputeHub 时自动连接**。收到首个有效样本后生效。默认密码只放在当前会话内存中。「断开」保留已保存的设置，「忘记密码」会断开监控、删除凭据并取消自动连接。

## 看懂一张卡

打开源码版演示看板的 **atlas-01**。GPU 2 和 GPU 6 都空闲，排在最前面。GPU 3 虽然也剩余超过 48 GiB 显存，但仍有任务运行。按开头的选卡条件，应选 2 和 6。

![atlas-01 详情。GPU 2 和 6 空闲，GPU 3 可共享，GPU 0 有两个计算进程](docs/images/node.png)

| 状态 | 判定 |
| --- | --- |
| 空闲 `free` | 未发现计算任务，利用率为 0%，已用显存小于 1 GiB。 |
| 可共享 `shared` | 未满足空闲条件，利用率低于 40%，剩余显存至少 8 GiB。使用前请征得许可。 |
| 忙碌 `busy` | 其余有效读数。 |
| 离线、过期或未知 | 不计入可用容量。 |

空闲表示采样时的观测结果。ComputeHub 看不到调度器预约，提交任务前仍需遵守集群规则。

### 温度和功率从哪里来

源码版复用现有 SSH 采样，从 NVIDIA 驱动直接读取每张卡的传感器数据。温度和功率都无需 IPMI、root 权限或额外连接。

| 指标 | 首选 NVML | 使用 `nvidia-smi` 时 |
| --- | --- | --- |
| GPU 温度 | `nvmlDeviceGetTemperature`，单位 °C | `temperature.gpu` |
| [单卡功率](docs/power.md) | `nvmlDeviceGetPowerUsage`，毫瓦除以 1000 得到瓦 | `power.draw` |

总览将功率取整，详情最多显示一位小数。温度或功率缺失时显示「—」。**单卡功率只覆盖这张 GPU，不能据此判断整机或机柜功耗。** 采集实现见 [probe.py](internal/collector/probe.py)。

## 订阅 GPU

在源码版总览点卡号，或在详情页点 **订阅**。铃铛表示正在关注，再点一次即可取消。订阅按服务器 ID 和 GPU 编号保存，换卡或重新编号后请核对。只有订阅的卡及其所在服务器会触发提醒。

| 提醒 | 触发条件 |
| --- | --- |
| 卡已空闲 | 从忙碌或可共享变为空闲，连续确认至少 10 秒。下次占用结束后可再次提醒。 |
| 持续高温 | 默认达到 85 °C 并持续 30 秒。阈值可调。 |
| GPU 异常 | 新增不可纠正的 ECC 错误，或服务器在线但连续 30 秒读不到这张卡的有效数据。 |
| 监控断连 | 曾在线的服务器意外失联持续 15 秒。每次中断每台只报一次，手动断开不报。 |

温度与 ECC 监测取决于驱动支持。断连表示监控连接中断，无法据此确认服务器是否关机。

Windows 默认开启桌面通知。可以关掉浏览器，电脑需保持唤醒且 ComputeHub 服务需继续运行。在 **订阅通知** 中可测试或关闭桌面通知，并查看本次运行最近 50 条记录。系统勿扰设置可能抑制弹窗。其他平台和 Mock 仅在看板内记录。

<details>
<summary>查看模拟通知截图（演示阈值调至 60 °C）</summary>

![订阅通知演示。四张模拟 GPU 中的一张触发了持续高温提醒](docs/images/alerts.png)

</details>

## 接入 Codex

每台服务器只需一条 SSH 长连接。所有项目的 MCP 客户端共用本机最近 5 分钟的采样缓存，查询不会再次登录服务器。

1. 保持真实看板运行，在 **设置 → AI 集成** 选择 Codex，点 **生成配置 → 复制配置**。页面会填入当前程序路径和端口，也支持生成 Cursor 和 Claude Code 的 JSON 配置。
2. 把配置加入用户级 `~/.codex/config.toml`。已有 `gpu_cluster` 时更新原条目。手写配置时将示例改成程序的绝对路径。
3. 重新加载 MCP 或新建 Codex 会话，在任意项目里试试开头的选卡请求。

```toml
[mcp_servers.gpu_cluster]
command = 'D:\Tools\ComputeHub\bin\ComputeHub.exe'
args = ["--mcp"]
```

使用非默认端口时，让 `args` 与真实看板一致，例如 `["--mcp", "--port", "9000"]`。

唯一的工具 [`cluster_overview`](docs/mcp.md) 无需参数，返回节点状态、CPU、内存和逐卡数据，包括最近 1 分钟与 5 分钟的利用率均值、峰值和独立样本数。它无法登录、修改连接、预订 GPU 或执行命令。服务未启动、处于演示模式或快照过期时，查询会报错。

## 采集开销与隐私

- **采样**　一次采集完成后，NVML 等待 3 秒，`nvidia-smi` 等待 12 秒。网页每秒更新本地快照，MCP 按实际采样时间去重。服务器页显示连接后前约 5 分钟测得的 CPU 占比、峰值内存、平均采集耗时和通信量。详见[数据字典](docs/data-model.md)。
- **存储**　用户配置目录下的 `ComputeHub/servers.json` 保存服务器列表，源码版的 `alerts.json` 保存订阅和阈值。密码和历史快照不写入这两个文件。Windows 下的配置目录为 `%APPDATA%\ComputeHub`。仅在可信个人账户下选择保存密码。
- **访问**　看板只监听 `127.0.0.1`，本机其他进程也可读取监控信息。请勿转发到公网。MCP 过滤登录账号和进程名，但会发送节点别名。桌面通知也可能显示别名。需要隐藏地址时请使用不含 IP 的别名。详见[安全边界](docs/security.md)。

## 开发与贡献

```sh
go test ./...
go vet ./...
go build ./...
python -I -B -S internal/collector/probe_test.py
node --test web/tasks.test.mjs
```

后两条命令分别运行可选的 Python 探针测试和前端任务列表测试。提交问题时请优先用 Mock 复现，移除截图、日志和配置里的地址、账号及凭据。

[构建与调试](docs/development.md) · [架构](docs/architecture.md) · [HTTP 与 SSE](docs/api.md) · [更新记录](CHANGELOG.md) · [MIT 许可证](LICENSE)
