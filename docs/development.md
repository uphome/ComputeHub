# 开发、构建与验收

最低 Go 1.26。首次构建需要拉取 go.mod 锁定的 Go SSH 依赖。以下 PowerShell 命令在仓库根目录执行。若 .tools/go 存在，检查脚本优先使用此本地工具链，否则使用 PATH 中的 Go。

```powershell
.\scripts\check.ps1
.\scripts\check.ps1 -Package
.\bin\ComputeHub.exe -port 8730
```

Windows 打包时使用 `-H=windowsgui`，双击启动和网页重启均无需终端。调试日志可用 `go run ./cmd/computehub` 查看。

已有程序运行时，先在「服务管理」中关闭对应服务，或指定 `-Package -Output bin/preview.exe` 并用 `-port 8731` 并行验收。网页来自内嵌资源，修改后请重新编译并刷新浏览器。其他系统使用 `go test ./...`、`go vet ./...`、`go build ./cmd/computehub` 即可。

## 变更检查

- 修改 Go 后用 gofmt 格式化，单元测试与被测文件同包或相邻。测试均可离线运行，不依赖真实集群。
- 测试覆盖固定时间的 Mock、可用性边界、缓存回绕、订阅唤醒、HTTP 状态码、SSE 连续事件与静态入口。
- 使用 -mock 验证总览中 5/6 台在线、8/28 张卡空闲。可共享数量根据模拟负载变化。atlas-01 的 GPU 2 和 6 应排在最前，nova-02 不得列出空闲卡。
- 切换趋势、暂停和恢复。检查详情、任务、设置、窄窗口、离线及恢复。停止服务后浏览器应显示重连提示，再启动后应恢复更新。
- 如果浏览器只显示静态框架，检查监听端口、脚本请求和事件流，确认已重编译。不要直接双击 web/index.html。

## SSH 回归

- 默认使用内存替身测试凭据。Windows 可显式设置 `COMPUTEHUB_TEST_VAULT=1` 后运行 `go test ./internal/service -run TestWindowsVault -count=1`。测试仅创建、读取和清除随机命名的虚构条目。
- Go 测试使用临时目录和临时的回环 SSH 服务，覆盖主机密钥变化、密码错误、网络中断后重新登录、退避与取消、连续请求、主动断开、跨站请求拒绝、配置持久化和过期判定。绝不使用开发者凭据作为测试数据。
- 可选执行 `python -I -B -S internal/collector/probe_test.py` 验证模拟的 nvidia-smi 解析、进程映射和心跳退出，无需 GPU。该测试没有测量真实驱动性能。
- 真实验收需用户在面板手动登录。核对两帧之间采样时间、GPU 索引、显存、进程与服务器侧读数，再确认断开后采集器退出。

## 文档约定

中文文档使用 UTF-8、相对路径和可运行示例。用“已交付、规划、待评估”区分状态。API 变更需写明字段、单位、缺失含义、错误与测试。设计记录使用 docs/decisions/NNNN-topic.md，包含背景、决策、代价及复审条件。示例只用虚构标识。
## 发布

发布文件使用 `python -I -B -S scripts/release.py` 构建。脚本要求空的 dist 目录，生成 Windows、Linux、macOS 各两个架构的可执行文件和 checksums.txt。用 `-trimpath` 去除本机构建路径，关闭 VCS 元数据和 cgo。发布脚本会检查两种 Windows 架构的 PE 子系统。发布前运行测试并核对二进制的架构、文件名、SHA-256 和启动行为。确认 Windows 版在 `--mcp` 模式下仍能通过标准输入输出管道完成初始化及查询。

测试自动打开时使用空白配置和独立端口。重复运行应打开同一看板并返回，模式冲突应明确报错。无人值守或 CI 请带 `--no-open`。确认 Mock 页面不生成 MCP 配置，真实测试实例生成的命令是它自己的绝对路径，非默认端口包含在参数内。请勿上传含个人路径的截图。
