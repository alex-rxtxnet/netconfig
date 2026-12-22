# 快速入门

本指南按顺序引导您从全新的 NetConfig 安装到第一份配置快照。示例使用实验室中的 MikroTik RouterOS 设备和 CSV 设备清单。由于截图显示英文界面，Web UI 标签保留英文。

请先完成[安装](installation.md)。请使用管理员账户和隔离的测试设备，而非生产设备。

## 配置顺序

1. [首次登录和密码更改](getting-started/access.md) — 登录并更改初始管理员密码。
2. [设备凭据](getting-started/device-profile.md) — 创建包含设备用户名和密码的组。
3. [轮询配置文件](getting-started/profiles.md) — 设置命令、CLI 提示符和其他设备连接参数。
4. [设备清单源和分配规则](getting-started/inventory.md) — 从 CSV 导入设备，并将其与配置文件和凭据关联。
5. [轮询和更改历史记录](getting-started/polling.md) — 执行首次轮询，检查无变化结果、diff 和运行详情。

请按顺序阅读各页面：每一步都会使用之前创建的对象。完成后，请继续阅读[界面参考](interface.md)、[配置](configuration.md)和[安全](security.md)。
