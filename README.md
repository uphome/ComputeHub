# ComputeHub

**One dashboard for your GPUs. One tool for your AI.**<br>
一个看板掌握所有 GPU，一个工具让 AI 感知算力。

ComputeHub 通过 SSH 把多台 Linux 服务器的 NVIDIA GPU 使用情况汇总到本地看板。你可以直接查看每张卡的负载和剩余显存，也可以在任意项目里通过只读 MCP 工具让 Codex 帮你选卡。

> 找一台有两张空闲 GPU 的服务器，每张至少剩 48 GiB 显存。优先选过去 5 分钟负载低的，给我机器名和卡号。

每台服务器只需一条 SSH 长连接。看板和所有 MCP 客户端共享最近 5 分钟的采样数据，多个项目同时查询也不会增加 SSH 连接。

[快速体验](#快速体验) · [连接服务器](#连接服务器) · [接入 Codex](#接入-codex) · [订阅 GPU](#订阅-gpu) · [安全边界](docs/security.md) · [MIT 许可证](LICENSE) · [English](README.en.md)

![ComputeHub 模拟集群总览，显示六个节点、GPU 分布、利用率趋势和空闲卡列表](docs/images/overview.png)

*截图使用内置模拟数据。总览按服务器排列 GPU，右下角按剩余显存列出空闲卡。*

总览在每张 GPU 的编号下显示功率，悬停或点击服务器可看精确读数。功率由 NVIDIA 驱动提供，缺失时显示「—」。详见[单卡功率](docs/power.md)。

## 快速体验

在**打开看板的电脑**上下载对应的 [Release](https://github.com/uphome/ComputeHub/releases/latest)。无需在 GPU 服务器上放置这些文件。

| 系统 | Intel / AMD 64 位 | ARM64 |
| --- | --- | --- |
| Windows | [Windows x64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-windows-amd64.exe) | [Windows ARM64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-windows-arm64.exe) |
| Linux | [Linux x64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-linux-amd64) | [Linux ARM64](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-linux-arm64) |
| macOS | [Intel Mac](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-darwin-amd64) | [Apple 芯片](https://github.com/uphome/ComputeHub/releases/latest/download/ComputeHub-darwin-arm64) |

- **Windows**　把下载的文件放在固定目录，双击运行。当前源码构建的 Windows 版在后台运行，可在看板右上角选择「服务管理」关闭或重启。旧版如 v0.3.1 仍会打开终端，按 `Ctrl+C` 可停止。
- **Linux / macOS**　在下载目录执行 `chmod +x ComputeHub-linux-amd64`，然后执行 `./ComputeHub-linux-amd64`。两条命令中的文件名都要换成你实际下载的版本。

程序会打开 [本机看板](http://127.0.0.1:8730/)。首次使用请[连接服务器](#连接服务器)。重复启动同端口、同模式的程序会打开已有实例。使用 `--no-open` 可关闭自动打开浏览器。Release 附有 [SHA-256 校验清单](https://github.com/uphome/ComputeHub/releases/latest/download/checksums.txt)，当前发布文件未做平台代码签名。

**只想看效果？** 在终端给程序加上 `--mock --port 8731` 参数。例如在 Windows 下载目录运行 `.\ComputeHub-windows-amd64.exe --mock --port 8731`。

## 从源码构建

```sh
git clone https://github.com/uphome/ComputeHub.git
cd ComputeHub
```

在仓库根目录用 **Go 1.26 或更高版本**构建。网页、采集器和 MCP 客户端都打包在同一个可执行文件里，无需 Node.js、数据库或本机 GPU。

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

打开 [演示看板](http://127.0.0.1:8731/)，点击 **atlas-01**。详情页把空闲的 GPU 2 和 GPU 6 排在最前面。GPU 3 虽然也有超过 48 GiB 可用显存，但已有任务在运行，因此不满足上面的空闲条件。

![atlas-01 模拟详情，GPU 2 和 GPU 6 空闲，GPU 3 可共享，其余卡正在使用](docs/images/node.png)

演示模式不读取 SSH 配置，也不连接服务器。按 `Ctrl+C` 退出。需要同时运行真实看板时，保留演示端口 8731 即可。

## 连接服务器

**本机**需要系统 OpenSSH 才能导入配置或用密钥登录。**远端**需要 Linux、可读的 `/proc`、Python 3.6+ 标准库、NVIDIA 驱动以及 NVML 或 `nvidia-smi`。无需安装 Python 包、申请 sudo 权限或部署常驻服务。

1. 启动下载的程序或源码构建产物，打开 [服务器页](http://127.0.0.1:8730/#servers)。使用链接中的 `127.0.0.1`。
2. 点击 **导入 SSH 配置**，从 `~/.ssh/config` 勾选直连节点，或者点 **添加服务器** 手填地址、端口和用户名。首次管理时，在 Windows 系统弹窗或启动程序的终端核对网页上的六位编号。
3. 首次连接某台主机时，先在终端用 SSH 连接并向管理员核对主机指纹。确认后点击看板里的 **连接**，选择本机密钥、SSH 代理或账号密码。
4. 在 **集群总览** 查看所有节点，点开服务器检查显存和进程。**我的任务** 按各节点的登录账号筛选。

**想让更新后自动恢复监控？** 在 Windows 的「服务器 → 连接」中选择「记住密码 → 在此电脑上（Windows 凭据管理器）」，勾选「启动 ComputeHub 时自动连接」。每台服务器只需设置一次，收到第一个有效样本后生效。只想跨应用重启保留时，选择「直到注销 Windows」。使用 SSH 密钥也可单独勾选自动连接。

默认仅保留本次连接的密码。「断开」保留已保存的登录设置。「忘记密码」会断开对应监控、删除凭据并取消该服务器的自动连接。改密码前先忘记旧密码。也可以从服务器页「清除全部密码」。仅在受信任的个人账户下保存，详见[安全边界](docs/security.md)。

目前支持直连及 SSH password 认证。跳板机、交互式挑战和二次验证暂不支持。关闭标签页后采集仍在继续。点 **断开** 可结束单台采集。

要结束整个看板，请点右上角 **服务管理 → 关闭服务**。选 **重启服务** 会在原端口重新启动，页面自动刷新。两项操作都会结束当前实例的监控、清空临时密码和采样历史，保留服务器列表，不会停止远程任务。未开启自动连接的服务器需手动连接。模拟看板只控制自身。

首次采样成功后，遇到网络中断或采集超时会自动重连，等待时间依次为 5、10、30、60 秒，之后每分钟一次。服务器页显示重试倒计时，可点 **停止重连**。认证或主机密钥校验失败时停止，请核对后手动连接。过期数据不计入可用算力。

## 订阅 GPU

在「集群总览」点 GPU 编号，或进入服务器详情点「订阅」。首次管理需核对本机弹窗的编号。铃铛表示已订阅，再点一次即可取消。订阅按服务器 ID 和卡号保存，换卡或重新编号后请核对。

- 卡从忙碌或可共享变为空闲，连续确认至少 10 秒后提醒一次。再次被占用后会重新等待。
- 默认温度达到 85 °C 持续 30 秒、新增不可纠正的 ECC 错误，或服务器在线但卡连续 30 秒无有效读数时提醒。温度与 ECC 取决于驱动支持。
- 订阅卡所在服务器意外失联持续 15 秒时提醒。同一次中断只报一条，手动断开不报。监控失联无法判断服务器是否关机。

Windows 默认开桌面通知。在「订阅通知」可发送测试、改高温阈值、关闭桌面通知或查看本次运行最近 50 条记录。可以关网页，请保持 ComputeHub 运行、电脑唤醒且 SSH 已连接。系统通知权限和勿扰设置会影响弹窗。其他平台和 Mock 仅有看板记录。此功能在源码版中提供，旧版 v0.3.1 不包含。

## 接入 Codex

在真实看板的 **设置 → AI 集成** 选择 Codex，点 **生成配置** 和 **复制配置**。路径与端口会自动填入。设置页也可生成 Cursor 和 Claude Code 的 JSON 配置。

保持真实看板运行。在用户级 `~/.codex/config.toml` 中添加以下配置，把 `command` 换成构建产物的**绝对路径**。如果已有同名配置，更新原条目即可。

```toml
[mcp_servers.gpu_cluster]
command = 'D:\Tools\ComputeHub\bin\ComputeHub.exe'
args = ["--mcp"]
```

重新加载 MCP 或新建 Codex 会话。在任意项目中试试这条指令。

> 调用 `cluster_overview`，按节点筛选至少两张 `free` 卡、每张剩余显存至少 49152 MiB 的机器。列出卡号、最近 5 分钟的利用率峰值和样本数。样本不足时说明情况，只给建议。

`cluster_overview` 是唯一的 MCP 工具，无需参数。它返回节点状态、CPU、内存和逐卡统计，包括 1 分钟与 5 分钟的平均利用率、峰值和独立样本数。它不能登录、修改连接、预订 GPU 或执行远程命令。服务未启动、处于演示模式或快照过期时，查询会报错，也不会自行发起 SSH。详见 [MCP 接口](docs/mcp.md)。

## 怎样判断一张卡能不能用

| 状态 | 判定与使用建议 |
| --- | --- |
| 空闲 `free` | 未发现计算进程，利用率为 0%，已用显存小于 1 GiB。再检查空闲时长和近期峰值。 |
| 可共享 `shared` | 未满足空闲条件，利用率低于 40%，剩余显存至少 8 GiB。使用前先征得许可。 |
| 忙碌 `busy` | 其余有效读数。 |
| 离线、过期或未知 | 不计入可用容量。 |

**空闲只描述观测结果。** ComputeHub 看不到调度器预约，也无法保证下一秒仍有余量。提交任务前请遵守集群规则。

## 采集开销与隐私

- **采样频率**　优先使用 NVML，每次采集完成后等待 3 秒。降级到 `nvidia-smi` 后等待 12 秒。网页每秒更新本地快照，MCP 按远端采样时间去重。
- **实测开销**　每次连接的前约 5 分钟，服务器页显示探针的单核 CPU 占比、峰值内存、平均采集耗时和通信量。测量结束后保留结果，GPU 采集继续。单位和范围见[数据字典](docs/data-model.md)。
- **本地数据**　服务器列表保存在用户配置目录的 `ComputeHub/servers.json`。Windows 路径为 `%APPDATA%\ComputeHub\servers.json`。SSH 密码默认仅保留在当前监控会话的内存中。可在 Windows 上按服务器选择保存。密码和历史快照均不写入配置。
- **访问范围**　看板只监听 `127.0.0.1`。请在可信的个人电脑上运行，不要转发到公网。MCP 会过滤登录账号和进程名，但节点别名仍会发给 AI 客户端。需要隐藏 IP 时，请使用不含地址的别名。

## 开发与贡献

```sh
go test ./...
go vet ./...
go build ./...
python -I -B -S internal/collector/probe_test.py
```

最后一项是可选的 Python 探针测试，无需 GPU。提交问题时请优先用 Mock 复现，并移除截图、日志和配置中的地址、账号及凭据。

[构建与调试](docs/development.md) · [架构](docs/architecture.md) · [HTTP 与 SSE](docs/api.md) · [路线图](docs/roadmap.md) · [更新记录](CHANGELOG.md)

## 许可证

ComputeHub 采用 [MIT 许可证](LICENSE)。Copyright © 2026 uphome.
