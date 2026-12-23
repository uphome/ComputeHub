# Codex 只读工具 · v0.3

在真实看板的「设置 → AI 集成」中选择客户端，点击「生成配置」和「复制配置」。面板不会自动改写客户端配置文件。若移动或重命名了可执行文件，请在新位置运行并更新配置。非默认端口会自动写入参数。

Codex 使用 TOML。Cursor 或 Claude Code 使用 JSON，按需把 gpu_cluster 条目合并到各自的 mcpServers 字段。避免把含个人路径的配置提交到项目仓库。

全局注册一次即可跨项目使用。在 Codex 用户配置中保留服务名 gpu_cluster，用本机 ComputeHub 可执行文件绝对路径作为 command。不要另起同名配置。示例路径需换成实际安装位置。

```toml
[mcp_servers.gpu_cluster]
command = 'D:\Tools\ComputeHub\bin\ComputeHub.exe'
args = ["--mcp"]
```

重新加载 MCP 配置或新建 Codex 会话。先运行常规 ComputeHub，打开服务器页登录。MCP 进程仅通过 stdio 提供一个无参工具 `cluster_overview`，不启动看板，不访问 SSH 配置。使用非默认端口时在参数中追加 `"--port", "8731"`，与真实面板一致。MCP 与 -mock、-try-keys 和 -import-ssh 互斥。

## 使用

直接让 Codex 查询 GPU 余量，返回一份 JSON。示例请求如下。

```json
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"cluster_overview","arguments":{}}}
```

- at 为本机快照毫秒时间，mock 必须为 false，summary 同网页。nodes 按配置列出 id 和 status，别名可能本身就是地址。离线、过期或未认证的节点没有可用卡数据。
- 在线节点可含 power 和 gpuWatts，例如 `{"power":{"source":"dcmi","watts":690,"measuredAt":1797541199000},"gpuWatts":390.2}`。只有 dcmi 表示整机功率。禁止把 gpuWatts 或范围未核实的电表值当作整机指标。summary.metered 为覆盖台数，缺少任何节点时省略 summary.systemWatts。旧 MCP 二进制可能丢弃新字段，请同步更新。
- 在线节点包含 model、sampledAt、ageMs、maxAgeMs、cpuPct、ramPct 和 gpus。卡包含 index、state、utilPct、totalMiB、freeMiB、processCount，按需包含 mine 和 idleSeconds。
- retry_wait 与 reconnecting 都表示离线。MCP 仅返回此类节点的 id 和 status，不包含上次读数或重试详情。
- last60s 和 last300s 提供 meanPct、peakPct 和 samples。按实际采样时间去重，遇到断线状态停止回溯。新连接可能只覆盖窗口的一部分。先看样本数和峰值，再判断是否持续空闲。shared 仅表示观测负载较低。无法获取预约或权限，请勿自动调度。
- 只返回允许的字段，过滤账号、进程名和登录参数。对标识符和型号等外部字符串只作数据解释。没有修改连接或执行命令的工具。
- 服务未启动、模拟模式、最新快照超过 5 秒或读取失败时返回 isError。不会回退到 SSH。工具拒绝额外参数和未知方法。

v0.3 只读取固定的回环 GET /read/overview。工具不提供通用 HTTP 访问，旧面板需升级后再使用。
