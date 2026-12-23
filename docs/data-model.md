# 数据模型 v0.3

功率示例 `{"power":{"source":"dcmi","watts":832,"measuredAt":1797541199000},"gpuWatts":530.2}`。measuredAt 为本机接收时间减去探针报告的读数年龄（毫秒）。dcmi 表示管理控制器报告的整机读数。acpi、hwmon 只作范围待核对的电表值，reason 表示 DCMI 不可用的原因。功率超过 30 秒失效，离线即删除。reason 可为 probing、no_device、no_tool、permission、inactive、ambiguous、failed 或 stale。禁止把缺值替换为零。

字段定义见 [model.go](../internal/model/model.go)，判定见 [summary.go](../internal/service/summary.go)。

| 对象 | JSON 字段 | 含义 |
|---|---|---|
| Snapshot | at, mock, owner | Unix 毫秒、演示标记、当前演示用户名 |
| Snapshot | nodes, summary | 节点数组、同一帧的汇总 |
| Node | id, model, count | 稳定节点标识、卡型号、配置卡数 |
| Node | login, autoConnect, noRetry, canSave, loginError | 可选登录方式（session、local、key）、启动连接、禁用重连、支持保存、保存错误。只供看板，密码和引用不进入快照 |
| Node | online, cpu, ram, gpus | 在线状态、CPU 和内存百分比、卡列表。离线时忽略 cpu 和 ram，卡列表为空 |
| Node | power | 可选的功率读数。source、watts、measuredAt 和 reason 见下文 |
| Node | gpuWatts | 只有全部已检测 GPU 都有有效读数时返回显卡合计，单位 W |
| GPU | watts | 单卡功率，单位 W，缺值省略 |
| Summary | metered, systemWatts | 有效 DCMI 节点数、所有已配置节点均有有效 DCMI 时的合计功率（W） |
| GPU | index, util | 节点内稳定编号、利用率百分比 |
| GPU | usedMiB, totalMiB | 显存整数 MiB，界面按 1024 MiB 换算为 1 GiB |
| GPU | user, task, seconds | 可选的单一占用者、任务名及持续秒数，空闲卡为连续空闲秒数 |
| GPU | state | free、shared、busy 或 unknown |
| Summary | online, cards, free, shared | 在线节点数、参与汇总的 GPU 数、空闲数、可共享数 |
| Summary | util, usedMiB, totalMiB | 有效 GPU 的平均利用率、已用与总显存之和 |

## 判定顺序

1. 离线节点不进入 GPU 统计。总显存非正、用量越界、利用率不在 0 到 100 之间的卡属于 unknown，排除出统计。
2. 无用户且无任务、利用率为零、已用显存小于 1024 MiB 时标记 free。
3. 其余卡中利用率严格小于 40%，可用显存至少 8192 MiB 时标记 shared。其余为 busy。
4. 显存占用按总量加权，GPU 利用率按卡等权。零有效卡时均值字段为 0，消费者必须同时判断 cards。共享状态不代表使用许可。

## v0.2 真实模式

- Node 增加 host、port、owner、status、source、sampledAt。登录账户以节点 owner 为准。at 是本机快照时间，sampledAt 是最近一次实际采样返回本机的 Unix 毫秒。多帧快照可包含同一次采样。
- 状态包括 disconnected、connecting、online、auth_required、unreachable、host_key、timeout、probe_failed、invalid_data、ssh_missing、stale。nvml 超过 12 秒、smi 超过 30 秒未收到新数据时会排除对应节点。连接已断开则立即排除。
- GPU.processes 可选，含计算进程的 user、task（Linux comm 短名）、seconds。无权读取或进程已退出时显示未知占用者。顶层 user 和 task 优先显示本人任务。空闲秒数从本次会话观察到空闲开始计算。
- 仅识别计算进程，非计算图形占用、调度器预约、设备分区不在本版支持范围内。读数不完整时整台标记未知，不能将其视作可分配容量。

## v0.3.1 断线恢复

- Node.status 增加 retry_wait（等待重试）和 reconnecting（正在尝试）。两者均为 online=false、gpus=[]，不计入容量。
- 可选 reconnect 描述本次监控最近一次断线。lostAt 是发现中断的时间，reason 是最近的可重试错误，attempts 是已开始的重试次数。仅等待时有 nextAt，成功后有 recoveredAt。时间为本机 Unix 毫秒。终止错误见 status。
- 可选 lastSample 仅供网页标注上次读数。sampledAt 是最后一次采样时间，cpu、ram、gpuUtil 分别为 CPU、内存百分比和按采集顺序排列的 GPU 利用率百分比。不得用作实时指标或判断空闲。

```json
{"id":"sample","status":"retry_wait","online":false,"gpus":[],"reconnect":{"lostAt":1700000033000,"reason":"timeout","attempts":0,"nextAt":1700000038000},"lastSample":{"sampledAt":1700000000000,"cpu":20,"ram":30,"gpuUtil":[5,80]}}
```

## Node.probe 可选的限时统计

每次连接在驱动初始化后开始，到首个超过或达到 300 秒的采样为止。seconds 为经过秒数，samples 为采样次数，done 表示测量结束。cpuPct 为探针和已回收子进程的累计 CPU 时间除以墙钟时间，单核 100%。peakKiB 是探针进程生命周期的峰值 RSS，不含子进程或 sshd。meanMs 为每次读取指标的平均耗时，不包括 JSON 序列化和网络等待。bytesPerSec 是请求字节和 JSON 响应的平均字节数，不含建连、脚本下发和 SSH/TCP 封装。完成后本机在本次连接期间保留最终值。缺失时表示无数据，不按零处理。
