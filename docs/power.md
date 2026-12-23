# 核验整机功率

适用于看板显示「传感器权限不足」或「DCMI 读数不可用」的节点。GPU 合计只包含本次枚举到的显卡，即使能读到每一张卡也无法确定整机输入功率。看板不会为此自动更改服务器权限。

## 交给服务器管理员的检查

请使用已有管理权限在目标服务器本机检查，每台核验一次。只需反馈是否支持、状态与瓦数，无需提供账号密码、设备序列号、管理地址或完整日志。

1. 检查系统已有的 ipmitool 路径。采集器目前识别 `/usr/bin/ipmitool` 和 `/usr/sbin/ipmitool`。
2. 如已有工具与本机 OpenIPMI 接口，请运行以下只读查询。

```sh
ipmitool -I open dcmi power reading
```

3. 记录 Instantaneous power reading 和 Power reading state。仅接受已激活且数值有效的瓦数。请对照该型号厂商的管理页面，核实传感器覆盖范围、单位和采样时间。
4. 如果管理员可以读到，而看板提示权限不足，说明还需确认一般账户可用的读取渠道。若管理员也读不到，请先确认该型号与固件是否提供 DCMI。权限不足本身不能证明有可用传感器。

## 接入边界

- 当前探针只用 SSH 账户已有的权限查询本机 DCMI 和 Linux 电表。看板的权限提示可能来自本机 IPMI 设备访问检查，也可能来自 Linux 电表文件。
- 请勿把整个 IPMI 设备开放给普通账户，也不要为看板提供管理员密码。若已有按节点授权的只读监控接口，可优先评估复用。接入额外接口需另行配置和开发。
- 若系统已通过 ACPI 或 hwmon 暴露电表，可由管理员确认其范围并为监控账户提供相应读数文件的只读访问。未核实测量范围的电表在详情页单列，不参与整机合计。
- 浏览器提醒只比较收到的整机样本。无读数、页面暂停或服务中断期间无法保证提醒。不能从这几台机器的功率推算整个机柜的供电余量。

参考 [ipmitool 的 OpenIPMI 说明](https://manpages.debian.org/bookworm/ipmitool/ipmitool.1.en.html#OPEN_INTERFACE)、[DCMI 读数实现](https://github.com/ipmitool/ipmitool/blob/master/lib/ipmi_dcmi.c)和 [Linux ACPI 电表文档](https://docs.kernel.org/hwmon/acpi_power_meter.html)。
