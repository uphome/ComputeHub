# 本地 HTTP 接口 v0.3

默认使用 http://127.0.0.1:8730。真实模式需要先访问根页面获得当前进程的 HttpOnly、SameSite=Strict Cookie。API 仅接受本机指定 Host，拒绝跨站读取。独立 Mock 实例提供只读演示数据，并允许管理本实例的生命周期。字段详见[数据字典](data-model.md)。

| 路径 | 响应 | 说明 |
|---|---|---|
| /api/cluster | Snapshot | 当前已发布快照，不触发采集 |
| /api/history?limit=60 | Snapshot[] | 由旧至新，省略 limit 默认 120，整数范围 1–300，越界返回 400 |
| /api/events | text/event-stream | 连接时立即推送最新快照。之后每次更新发送一条 data 行及空行，慢读者可跳帧 |

```powershell
$root = 'http://127.0.0.1:8730'
$null = Invoke-WebRequest "$root/" -SessionVariable localSession
$frame = Invoke-RestMethod "$root/api/cluster" -WebSession $localSession
$frame.mock
$frame.summary
$frame.nodes | Select-Object id, power, gpuWatts
(Invoke-RestMethod "$root/api/history?limit=60" -WebSession $localSession).Count
```

功率通过现有快照返回。示例 `{"power":{"reason":"permission"},"gpuWatts":285.3}` 表示整机功率不可用，当前仅有显卡功率。没有新增管理接口。整机提醒值按服务器保存在当前浏览器 localStorage，模拟模式使用独立键。

SSE 每条消息是完整快照。以 at 去重。断开后通过 EventSource 自动重连，客户端用 history 补回窗口。无增量补发或持久化保证。监控接口拒绝写请求。Mock 中所有帧均含 `"mock":true`，不得用于真实调度。

## 本机连接管理

普通 API Cookie 不能管理连接。网页首次管理时 POST /manage/unlock，需下述同源及表单头，另带 X-Confirmation 六位编号。在本机确认后返回 204 和独立的 HttpOnly 管理 Cookie，授权失败返回 403。已有管理 Cookie 时无需重复确认。

`POST /manage/servers` 仅在真实模式开放。请求需同源 Origin、管理 Cookie、X-ComputeHub 为 manage，表单编码 application/x-www-form-urlencoded，大小上限 32 KiB。禁止将凭据放到地址栏或日志。

| action | 字段 | 行为 |
|---|---|---|
| discover | 无 | 返回 options 供选择，调用本地 ssh -G，不登录 |
| import | 可重复的 selected | 按主机别名从本机重查并保存 |
| add | id、host、port、user | 增加手填直连项 |
| connect | id、method，可选 user、save、auto、retry | password 需带 password，key 使用 OpenSSH，saved 复用该记录绑定的账号及密码 |
| disconnect / remove | id | 取消连接及待执行的重试。disconnect 保留登录设置，remove 删除对应凭据和配置 |
| forget | id 必填 | 停止该监控并删除密码及自动连接设置 |
| forget_all | 不传 id | 清除本列表所有已保存密码并断开相关监控，不影响仅内存连接或密钥 |

`save` 省略或为空时仅内存，Windows 密码方式可选 `session` 或 `local`（最多 2560 字节）。`auto=on` 仅支持保存密码、复用密码或密钥，默认关闭。`retry=off` 关闭首次成功采样后的断线重连。例 `action=connect&id=demo&method=saved&auto=on`。有已保存密码时须先忘记才能换账号或认证方式。

保存操作在首次有效采样后执行。节点 loginError 报告保存或清理失败。credential_missing 表示未找到对应凭据，vault_failed 表示系统凭据操作不可用，均不会降级使用其他认证方式。

成功返回 200 且 error 为空，连接结果通过节点 status 异步更新。参数、重复、忙碌等返回 400 及错误码。访问受限返回 403。没有远程命令参数。

重连期间再次 connect 返回 busy。节点状态 retry_wait 和 reconnecting 都表示离线。disconnect 可随时停止重试。只读请求不会触发登录。

新增字段尽量保持向后兼容。更改字段名、类型或单位需要同步迁移说明、测试和前端。

## 管理本机服务

`POST /manage/service` 与连接管理共用同源校验、管理 Cookie 和请求头。仅接受一个表单字段，例如 `action=restart` 或 `action=stop`，上限 128 字节。拒绝 URL 参数、重复字段和自定义命令。Mock 只开放本实例的 unlock 与 service 管理路径。

请求有效返回 202 表示已接受。参数无效返回 400，未授权返回 403，正在退出时返回 409。202 响应及 `HEAD /` 提供 `X-ComputeHub-Instance` 随机实例标识，仅用于区分重启前后的服务，不提供任何授权。重启成功后需重新获取会话。

## MCP 只读入口

GET /read/overview 仅限真实模式、指定本机 Host、无 Origin 和 Sec-Fetch-Site、X-ComputeHub 值为 read。无 Cookie，无参数，不提供管理功能。成功返回 [精简视图](mcp.md)，缓存过期返回 503，不合规的访问返回 403。
## 本机启动与配置

- HEAD / 通过 X-ComputeHub-Dashboard 返回 live 或 mock，供重复启动时识别同模式实例。只检查请求的本机端口，不跟随重定向。
- GET /api/mcp-config 仅在真实模式和有效网页会话下返回 command 字段，内容为正在运行的可执行文件绝对路径。设置页按需读取并在浏览器内生成配置。此字段可能包含本机用户名，MCP 只读响应不含该字段。
