# 设备凭据

## 添加凭据

打开 **Credentials → Add** 并填写：

- **Group ID** — 永久标识符，例如 `lab-devices`；创建后不能更改；
- **Display name** — 易读名称，例如 `Lab devices`；
- **Device username** 和 **Device password** — 有权在设备上执行配置文件命令的账户。

![输入密码前的凭据组表单](../../images/credentials.png)

选择 **Save**。密码经过加密存储，不会再返回到浏览器。截图中的密码字段特意留空。

添加设备清单源之前，请按照单独的[轮询配置文件](profiles.md)指南创建合适的配置文件。其中介绍命令、CLI 提示符、分批会话、enable、替换和配置文件测试。
