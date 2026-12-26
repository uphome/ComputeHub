# 架构与扩展路径

单进程拥有采集时钟和缓存。后端采用 Go 标准库和 x/crypto/ssh，浏览器运行原生 ES 模块。每个浏览器标签页共享一条 EventSource 连接供不同视图使用。

```text
cmd/computehub 组装
    service.Live 或 collector.Mock → service.Prepare → alerts.Observe → store.History.Add
                                                   ├─ Watch → GET /api/cluster
                                                   ├─ Watch → GET /api/events → 网页
                                                   └─ Recent → GET /api/history
web.Assets → HTTP 静态资源
```

| 目录 | 职责 | 修改示例 |
|---|---|---|
| cmd/computehub | 依赖组装、启动和采样节拍 | 改端口、选择采集源 |
| internal/model | 共享结构与 JSON 名称 | 添加温度字段，明确缺值 |
| internal/collector | 数据源和演示场景 | 加一台模拟节点 |
| internal/service | 状态、有效性和集群汇总 | 更改可共享规则 |
| internal/alerts | 订阅、事件判定、内存记录和本机桌面通知 | 新增异常判定 |
| internal/store | 内存环形缓存和订阅通知 | 调整查询窗口 |
| internal/api | 输入校验、响应编码、SSE 生命周期 | 添加只读查询 |
| web | 嵌入资源、路由和展示 | app 管交互，overview 管矩阵，details 管卡片，charts 管绘图 |

## 生命周期与一致性

仅模拟模式启动时倒填 299 个模拟时间点并写入当前帧，再按秒追加。缓存保留 300 帧，满后覆盖最旧帧。写入时关闭本轮信号通道并换新。读取最新帧和获取下一次通知在同一读锁内完成，避免读写交错导致漏掉通知。JSON 编码在锁外发生。慢浏览器可以跳帧，避免无界队列。

快照写入后保持不可变。Recent 复制外层切片，里面的节点和 GPU 数组仍共享。不得通过返回值回写。浏览器初始连接和重连时取历史，再按 at 去重。每个窗口独立暂停。

## 真实采集

internal/connection 负责发现、本机配置与 SSH 传输。internal/service.Live 在每个连接启动一个可取消工作循环，等待首帧时状态为 connecting。internal/collector.Stream 驱动嵌入的 probe.py，每次请求一帧，检测超时、解析缺值并标记来源。读写资料和等待网络时不占用快照锁。

每个节点最多一个活动工作循环，断开后忽略迟到的帧。每秒从所有连接提取快照并复制 GPU 切片，以便独立做过期判定和汇总。没有在线数据时显示连接管理页。密码登录使用 Go SSH，本机密钥模式使用 OpenSSH，二者共享采集协议。首次采样成功后，每台机器由同一个工作循环负责断线恢复和取消。详见 [ADR 0004](decisions/0004-reconnect.md)。

真实看板启动时仅对已授权配置执行自动连接。service 管理凭据的生命周期，Windows 使用系统凭据管理器，其他平台默认仅内存。Mock 和 MCP 均不启动连接。详见 [ADR 0006](decisions/0006-login.md)。

单卡功率随现有 GPU 样本返回，不启动独立轮询。详见 [ADR 0008](decisions/0008-gpu-watts.md)。

## 订阅通知

按秒发布前，alerts.Center 只对已订阅的卡观察新采样。写入时只更新内存，Windows 提交由单独的有界队列处理。配置由管理接口单独落盘。网页通过快照版本号获取通知，关闭网页仍继续工作。详见 [ADR 0009](decisions/0009-alerts.md)。

## 扩展演练

1. 新指标先明确单位、可选性与兼容性，更新 model、数据字典和模拟样本。
2. 在 service 判断缺失或非法值，补边界用例。展示层消费后端提供的资源状态。
3. 在 UI 或新接口增加展示。修改 web 资源后重新编译。验收旧客户端行为和离线视图。

Source.Sample 始终从本地读取。internal/mcp 通过固定 GET 获取 service.OverviewFrom 生成的精简视图，stdio 模式在构建 Live 之前返回。网页管理使用单独的 /manage/ 路径和桌面确认。见 [ADR 0003](decisions/0003-read-only-mcp.md)。

## 本机启动

普通模式先绑定回环端口，绑定失败时对同一地址发送 HEAD 请求。仅当已有看板返回匹配模式且未要求批量导入或尝试密钥时，复用已有实例并退出第二个进程。独立端口用于并行演示。浏览器启动失败不影响服务运行。stdio 模式不触发端口绑定、重复启动检测或浏览器操作。

服务管理请求经桌面授权和参数校验后交给主程序。主程序关闭 HTTP 监听、事件流与采集会话，再按需重新启动。见 [ADR 0005](decisions/0005-service.md)。
