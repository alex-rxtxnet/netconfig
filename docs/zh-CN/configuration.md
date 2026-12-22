# 配置

运行参数由 `admin` 账户通过 Web UI 配置。设备、设备清单源和外部身份验证的机密均加密存储，不会返回到浏览器。第一台设备的图文配置说明请参阅[快速入门](getting-started.md)。

以下标签与截图中的英文界面一致。

## 设备清单源

打开 **Sources → Add source**，选择以下类型之一：

- **CSV file** — NetConfig 服务器上或其容器内的分隔符文件；
- **PostgreSQL**、**MySQL** 或 **SQLite** — 来自数据库的设备清单；
- **NetBox** — 通过 NetBox API 获取的设备。

CSV 或 SQLite 路径相对于 NetConfig 服务器，而不是管理员的计算机。容器必须能够读取该文件；如有需要，请在 Docker Compose 中添加相应的只读挂载。SQL 源接受一条只读 `SELECT` 或 `WITH` 查询。请使用仅具有最低必要权限的独立数据库账户。

对于 NetBox，请输入不含 API 路径的基础 URL，以及具有设备读取权限的令牌。NetBox 字段映射是固定的：ID、名称、主 IP、厂商和型号。在隔离实验环境之外请使用 HTTPS；**Allow HTTP in the lab** 会在不加密的情况下传输令牌。

对于 CSV 和 SQL，请在 **Field mapping** 选项卡中将列名映射到 **External ID**、**Device name**、**IP address**、**Vendor** 和 **Model**。外部 ID 在源内必须稳定且唯一。

![设备清单源字段映射](../images/source-device.png)

**Schedule** 选项卡用于配置：

- **Automatic synchronization**，以及每日同步的时间和时区；
- **Enable new devices** 和 **Enable returning devices** — 自动启用对新设备和恢复设备的轮询；
- **If a device disappears** — 禁用其轮询或仅标记为缺失；
- **Source active** — 暂时将源排除在同步之外，而不删除其设置。

**Save** 保存源。**Preview** 保存源、启动同步并打开导入的设备清单。每个源只管理自己的记录。如果同步失败或返回不完整数据，当前设备清单不会被替换。禁用轮询会保留配置历史记录。

## 凭据

在 **Credentials → Login groups** 中创建组，设置永久 **Group ID**、易读的 **Display name** 以及设备用户名和密码。ID 创建后不能更改。编辑时密码字段留空会保留先前的值。

![设备凭据组表单](../images/credentials.png)

如果命令需要特权模式，请打开 **Credentials → Enable passwords** 并创建有序密码组。系统会从上到下依次尝试，直到第一个成功。enable 密码组在轮询配置文件中选择，而不是在分配规则中选择。

## 分配规则

打开 **Assignment rules → Add** 并配置：

- **Scope**、**Vendor from source** 和 **Comma-separated models** — 匹配条件；
- **Polling command profile** — 命令和输出处理；
- **Credential group** — 连接凭据；
- **Connection methods** — SSH、Telnet 或 SSH via jump host 及其端口的有序列表；
- **Priority** — 数值越小越先检查，应用第一条匹配规则。

![分配规则和连接方法](../images/assignment-rule.png)

连接方法会从上到下依次尝试，直到第一个成功。对于 **SSH via jump host**，请先在 **SSH jump host** 中创建服务器。更改规则后，请重新同步源：仅保存表单不会重新计算现有分配。

设备清单为只读。设备分配通过规则和同步更改，而不是通过编辑设备行更改。

## 轮询设置

在 **Settings → Execution** 中设置：

- **Concurrent devices** — 1 到 100 台并发设备；
- **Connection, seconds** — 每种连接方法 1 到 300 秒；
- **Entire run, seconds** — 整个运行 30 到 3600 秒，包括分批重新连接；
- **Retry attempts** — 运行失败后重试 0 到 5 次；零表示只尝试一次。

同一台设备不能同时由两个运行进行轮询。配置文件可以将较长的命令列表拆分为多个会话。

**Settings → Global polling schedule** 每天按指定时间和时区轮询所有活动设备。它不会同步源；源计划在 **Sources** 中单独配置。启用计划后仍可手动轮询。

![执行设置、界面语言和轮询计划](../images/settings-execution.png)

## 存储和远程 Git

SQLite 存储设备清单、用户、设置和运行统计信息。Git 目录存储原始和处理后的快照及版本历史记录。

在 **Settings → Storage** 中可以更改 SQLite 和 Git 路径。现有文件不会自动移动。保存后，请选择 **Restart and apply** 并确认重新启动；活动轮询将中断。重新启动前仍使用原路径。

如果启用 **Push new snapshots to remote Git**，每次新的本地提交后都会执行推送。远程推送失败不会删除本地快照。请输入不含凭据的 URL、分支和一种身份验证方法：SSH 私钥、SSH 密码，或 HTTP 用户名和令牌/密码。**Check connection** 检查访问权限，**Push now** 按需推送本地历史记录。

![存储设置以及将快照推送到远程 Git](../images/settings-storage.png)

## 界面语言

在 **Settings → Interface language** 中可选择英语、俄语、德语、西班牙语和简体中文。所选语言在保存后立即应用，并对所有用户生效。

另请参阅[安全](security.md)、[轮询配置文件](getting-started/profiles.md)和[备份和恢复](backup-restore.md)。
