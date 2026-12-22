# 轮询配置文件

配置文件是可编辑的设备驱动程序。它们通过 **Profiles** 中的表单创建和修改，活动版本存储在 NetConfig 数据库中。无需单独的 YAML 文件来配置设备。

配置文件定义命令、CLI 提示符、分批执行、替换和可选表格解析。更改无需重新启动 NetConfig 即可应用于新轮询。配置文件版本会保留。

## 创建配置文件

打开 **Profiles → New profile**。在 **New profile ID** 中输入永久标识符，在 **Name** 中输入易读名称。该标识符随后用于设备分配规则。

每条命令都有稳定标识符、CLI 命令、输出文件名、超时和必需标志。必需命令失败会导致轮询不成功。**Commands per session** 将较长的命令列表拆分到多次连接；`0` 在一次连接中执行所有命令。**Delay between sessions** 和 **Maximum sessions** 用于保护较慢的设备。

**Initial session commands** 中的命令在每次连接登录后执行。其输出不会保存为快照。例如，Cisco 设备可以使用 `terminal length 0`。

## MikroTik RouterOS 配置文件示例

本示例展示如何为特定设备填写表单。其他平台的命令和提示符会有所不同。

在 **New profile ID** 中输入 `mikrotik-routeros`，在 **Name** 中输入 `MikroTik RouterOS`。将 **Commands per session** 保持为 `0`，以便通过一次连接执行所有命令。在第一行命令中设置：

- **ID**：`config`；
- **Command**：`export compact`；
- **File**：`config.txt`；
- **Timeout**：`60s`；
- **Required**：已启用。

![MikroTik RouterOS 配置文件表单](../../images/profile-mikrotik.png)

启用 **Interactive CLI**，使 NetConfig 在发送命令之前等待 RouterOS 提示符。在 **CLI prompt (regex)** 中输入：

```text
\[[^\]\r\n]+@[^\]\r\n]+\] > $
```

此表达式匹配 `[netconfig@MikroTik] >` 等提示符。本示例将初始会话命令留空。选择 **Test** 检查配置文件，然后选择 **Save**。

## 交互式 CLI 和 enable

Telnet 使用交互机制。除非配置交互式提示符或 enable，否则 SSH 会逐条执行命令；在这些情况下会打开 PTY shell。**CLI prompt (regex)**、**Login prompt** 和 **Password prompt** 使用 Go RE2 正则表达式。可选字段 **Continue prompt after connection** 定义在执行命令前需要处理的附加提示符。

对于具有特权模式的设备，请启用 **Enter privileged enable mode**，输入转换命令（例如 `enable`），并在 **Enable password group** 中选择组。enable 密码存储在加密凭据组中，而不是配置文件中。它们按配置顺序尝试。

## 替换

**Replacements** 选项卡中的规则在比较和存储前屏蔽机密并删除易变值。规则从上到下应用；捕获组通过 `${1}` 插入。运行时间、计数器和变化的时间戳等值不应产生虚假的配置更改。

## 输出解析

可选后处理可以筛选或跳过行、根据正则表达式命名组创建行、按分隔符拆分输出或读取固定宽度列。最后一个操作必须生成表格。即使解析失败，原始输出也会保留。解析器错误具有独立的结果类别。

使用 **Test** 选择设备并检查配置文件，而不创建生产运行、快照或 Git 提交。将配置文件分配给大量设备之前，请检查每条命令和会话。
