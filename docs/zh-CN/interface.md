# 界面参考

左侧导航将日常操作与管理功能分开。以下使用 `viewer`、`operator` 和 `admin` 角色。区域和按钮名称与截图中的英文界面一致。读取权限绝不会泄露已保存的设备机密。

## Devices

**Devices** 显示活动设备、地址、厂商、型号、分配的配置文件以及最近轮询的时间和结果。搜索字段按名称、ID 或地址筛选设备清单。列标题用于更改排序，底部面板控制分页。

选择设备可打开独立的历史记录选项卡。其中提供手动轮询、连接尝试、命令结果、已保存快照和版本比较。多个打开的设备会保留在 **Devices** 旁边的选项卡中。

![设备和轮询历史记录](../images/netconfig-overview.png)

- `viewer`：查看设备、历史记录、快照和比较；
- `operator`：还可通过 **Poll now** 启动运行；
- `admin`：相同的运行操作；分配通过规则更改。

在运行详情中，**Device connection** 显示已尝试的方法、端口、阶段和错误。**Command results** 显示每条命令的状态和会话编号。**Snapshot and diff** 打开特定命令的已保存版本。

## Search

**Search** 在已收集的配置中搜索文本，不会连接设备。提供两种模式：

- **Current snapshots** — 最近保存的快照；
- **History** — Git 版本，可通过 **From** 和 **To** 选择性地限制时间段。

输入 **Search text**，按需选择设备和 **Command / file**，然后选择 **Search**。结果显示设备、文件、行、片段和版本日期。选择一行可在匹配行打开快照。**Previous** 和 **Next** 用于翻页；结果不完整警告表示应缩小筛选范围。

所有角色均可搜索并打开可用结果。

![搜索当前快照和 Git 历史记录](../images/search.png)

## Logs

**Logs** 显示应用程序和审计事件：登录、管理更改、同步、轮询和错误。可按用户、对象和事件搜索。可以排序列并浏览页面。

- `viewer`、`operator` 和 `admin`：查看日志；
- Web UI 不提供日志管理和清理功能。

连接和命令错误更适合在相应设备的运行详情中检查：其中保留阶段、传输协议和每条命令的结果。

![应用程序和审计事件日志](../images/logs.png)

## Settings

**Settings** 包含界面语言、执行参数、全局每日计划、主密钥模式、SQLite 和 Git 路径、远程 Git、备份和恢复。此区域仅对 `admin` 开放。

**Save** 保存表单。轮询参数和语言立即应用。更改存储路径需要 **Restart and apply**；现有文件不会自动移动。主密钥模式的更改在服务或容器重新启动后应用。

![执行设置、语言和轮询计划](../images/settings-execution.png)

远程 Git 提供 **Check connection** 和 **Push now**。备份和恢复请参阅[单独指南](backup-restore.md)。

## Sources

**Sources** 从 CSV、PostgreSQL、MySQL、SQLite 或 NetBox 导入设备清单。此区域仅对 `admin` 开放。

- **Connection** 设置类型和连接参数；
- **Field mapping** 映射 CSV 或 SQL 列；NetBox 的映射是固定的；
- **Schedule** 控制每日同步以及新设备、恢复设备和缺失设备的策略。

![设备清单源字段映射](../images/source-device.png)

**Save** 保存源而不打开导入的设备清单。**Preview** 保存并同步源，然后打开设备清单。CSV 或 SQLite 路径指 NetConfig 服务器，而不是管理员的计算机。

## Credentials

**Credentials** 仅对 `admin` 开放，包含两个选项卡：

- **Login groups** — 可重复使用的设备用户名和密码；
- **Enable passwords** — 有序的特权模式密码组。

![设备凭据组表单](../images/credentials.png)

组 ID 永久不变；显示名称和机密可以更改。编辑时机密字段留空会保留当前值。已保存的密码不会再次显示在浏览器中。

## SSH jump host

**SSH jump host** 为无法从 NetConfig 服务器直接访问的设备配置中间 SSH 服务器。此区域仅对 `admin` 开放。

支持密码和带可选 passphrase 的 SSH 私钥。**Test connection** 仅连接跳板机，不会访问网络设备。创建服务器后，在分配规则中选择 **SSH via jump host** 和该服务器。当前主机密钥验证限制请参阅[安全](security.md)。

## Profiles

**Profiles** 设置命令、输出文件、超时、提示符模式、交互式 CLI 和 enable 模式。此区域仅对 `admin` 开放。

- **Commands per session**、**Delay between sessions** 和 **Maximum sessions** 将长轮询拆分为多次连接；
- **Replacements** 屏蔽易变或敏感值；
- **Output post-processing** 配置可选的输出到表格解析；
- **Test** 在所选设备上检查正在编辑的配置文件，不创建快照或 Git 提交。

![设备轮询配置文件示例](../images/profile-mikrotik.png)

**Save** 后更改应用于新轮询；现有快照不变。详情请参阅[轮询配置文件](getting-started/profiles.md)。

## Assignment rules

**Assignment rules** 将设备清单记录与配置文件、凭据组和有序连接方法关联。此区域仅对 `admin` 开放。

规则考虑源、厂商和逗号分隔的型号列表。**Priority** 数值越小越先检查，应用第一条匹配规则。**Add method** 添加备用方法，箭头更改顺序。更改规则后，请同步源以将其应用于导入的设备。

![分配规则和连接方法](../images/assignment-rule.png)

## Access

**Access** 仅对 `admin` 开放，包含四个选项卡：

- **Accounts** — 创建本地用户，更改密码、角色和活动状态，删除所选记录；
- **LDAP** — 目录服务器、组到角色的映射、检查和同步；
- **RADIUS** — UDP 服务器、共享密钥以及 `Class` 或 `Filter-Id` 到角色的映射；
- **Sign-in policy** — Local、LDAP 和 RADIUS 的顺序、允许的方法以及各自的 TOTP 要求。

![登录策略和 TOTP 要求](../images/sign-in-policy.png)

本地密码的最小长度为 12 个字符。详细配置请参阅[安全](security.md)。

## Statistics

**Statistics** 对所有角色开放，每 30 秒自动刷新。**Refresh** 按需更新数据。可选择 **24 hours**、**7 days** 或 **30 days**。

卡片显示设备数量、正常和问题状态，以及没有已完成轮询的设备。下方显示总运行次数、有更改的轮询、每日趋势、错误类别和问题设备。选择问题设备可打开其历史记录。

![设备、轮询和错误统计信息](../images/statistics.png)

## 轮询时间与快照更改时间

**Last poll** 显示最近一次轮询。快照版本记录特定内容的保存时间。如果轮询时间较新而版本保持不变，则表示 NetConfig 已成功检查设备且未发现更改。

| 结果 | 含义 |
| --- | --- |
| **Not polled yet** | 设备尚无已完成的轮询。 |
| **Data received** | 命令已执行；收集的内容未变化。 |
| **Data received, changes detected** | 命令已执行，并已保存新的配置版本。 |
| **Not all data received** | 某些命令失败；检查各命令结果。 |
| **Could not retrieve data** | 未获得可用结果；检查连接尝试和错误类别。 |
| **Polling cancelled** | 运行已取消；此结果不会替换已保存的配置。 |

完整的初始配置顺序请参阅[快速入门](getting-started.md)。
