## ComputeHub

在本机查看多台 NVIDIA GPU 服务器的占用情况。通过 SSH 只读采集，Codex、Cursor 和 Claude Code 可通过 MCP 查询同一份缓存。

### v0.3.1 更新

- 首次采样成功后，断网或采样超时会自动重连。等待时间依次为 5、10、30、60 秒，之后每分钟一次。认证或主机密钥校验失败时停止。
- 服务器页显示重试倒计时、断线原因、恢复时间和上次读数。过期数据不计入可用容量，也不会进入 MCP 的实时指标。
- 密码仅在当前监控会话的内存中保留。点击「停止重连」或「断开」可结束监控。升级后请重新登录。

### 选择下载文件

| 平台 | Intel / AMD 64 位 | ARM64 |
| --- | --- | --- |
| Windows | ComputeHub-windows-amd64.exe | ComputeHub-windows-arm64.exe |
| Linux | ComputeHub-linux-amd64 | ComputeHub-linux-arm64 |
| macOS | ComputeHub-darwin-amd64 | ComputeHub-darwin-arm64 |

1. Windows 双击即可在后台运行，从看板右上角的「服务管理」重启或关闭。Linux 和 macOS 先用 `chmod +x` 授予执行权限，再从终端运行。当前二进制未签名，SHA-256 请核对 `checksums.txt`。
2. 启动后打开 http://127.0.0.1:8730/ ，从「服务器」导入 SSH 配置。想先看演示时给程序加上 `--mock --port 8731`。
3. 「设置 → AI 集成」可以复制本机 MCP 配置。重复启动会打开同端口的已有看板。使用 `--no-open` 关闭自动打开浏览器。

升级前请先退出旧版。SSH 密码仅保留在当前会话内存中，重启后需重新连接。请在可信个人电脑上运行。

[English quick start](https://github.com/uphome/ComputeHub/blob/main/README.en.md) · [更新记录](https://github.com/uphome/ComputeHub/blob/main/CHANGELOG.md) · [MIT](https://github.com/uphome/ComputeHub/blob/main/LICENSE)
