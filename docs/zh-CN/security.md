# 安全

## 主密钥

NetConfig 使用 AES-256-GCM 加密设备密码、令牌和其他保存的机密。主密钥长度为 32 字节，以 64 个十六进制字符表示。请保留独立的受保护副本：备份归档不包含主密钥，没有主密钥就无法恢复加密机密。

有两种启动模式：

- `file` — 默认模式。NetConfig 从 `MASTER_KEY_FILE`、容器机密或 systemd 凭据读取现有密钥并自动启动。
- `manual` — 每次重新启动后，服务保持锁定，直到管理员在独立的 **Unlock secret storage** 表单中输入密钥。解锁后仍需要正常用户登录。

在 **Settings → Security** 中选择模式，重新启动后生效。当前密钥从不显示，也不会因此设置而更改。要从手动模式切换到文件模式，请输入包含相同密钥的文件的绝对路径：NetConfig 会在保存前验证该密钥。

![选择主密钥来源](../images/settings-security.png)

对于 systemd，请将密钥文件所有者设置为 `root:root`，权限设置为 `0600`。对于 Docker Compose 绑定挂载，请使用 `0444`，以便非特权容器读取密钥。请勿将密钥添加到 Git，也不要仅将其保存在数据库备份中。

## HTTPS 和会话

要使用 HTTPS，只需将反向代理指向 NetConfig 的 HTTP 端口 `8080`。无需在应用程序内配置 TLS。

反向代理必须传递标准标头 `X-Forwarded-Proto`。当其值为 `https` 时，NetConfig 会自动为会话 cookie 设置 `Secure` 标志；直接 HTTP 不设置此标志，以便隔离环境中的登录继续工作。

会话存储在服务器端，12 小时后过期，并使用 `HttpOnly` 和 `SameSite=Strict` cookie。用户退出会终止服务器会话。

## 本地用户和角色

本地密码使用 Argon2id 进行哈希处理；新密码的最小长度为 12 个字符。在 **Access → Accounts** 中，管理员可以创建用户、更改角色和密码、禁用账户或删除所选用户。现有用户名不能编辑。**New password** 留空会保留原密码。

![编辑本地用户](../images/change-password.png)

可用角色：

- `viewer` — 设备、历史记录、快照、搜索、日志和统计信息；
- `operator` — `viewer` 的权限以及通过 **Poll now** 手动轮询；
- `admin` — 所有运行操作和管理功能。

NetConfig 不允许删除或禁用最后一个活动管理员，也不允许移除其角色。更改自己的账户之前，请确保仍有另一个可用的管理员。

## LDAP

打开 **Access → LDAP → Add** 并填写：

- **Name** 和 **Priority** — 服务器名称和检查顺序；优先级数值越小，越早检查；
- **URL** — 受保护连接使用 `ldaps://server:636`；`ldap://server:389` 仅用于受信任的实验环境；
- **Base DN** — 用户搜索根；
- **Bind DN** 和 **Bind DN password** — 用于搜索的服务账户；Bind DN 留空表示匿名访问；
- **User filter** 和 **Username attribute** — 条目过滤器和登录名属性；
- **Groups and roles** — 完整组 DN、`=` 符号以及 `admin`、`operator` 或 `viewer` 角色，每行一个映射；
- **Default role** — 没有组映射匹配时使用的角色；
- **Synchronization interval, sec.** — 本地账户刷新周期；`0` 禁用自动同步；
- **Server participates in authentication chain** — 启用服务器而不删除其设置。

组映射示例：

```text
cn=netconfig-admins,ou=groups,dc=example,dc=local=admin
cn=netconfig-viewers,ou=groups,dc=example,dc=local=viewer
```

![LDAP 连接表单以及组到角色的映射](../images/access-ldap.png)

**Test connection** 检查表单中输入的参数并显示找到的用户数。**Save server** 保存服务器。**Synchronize now** 根据已保存的 LDAP 服务器更新本地账户。编辑时 Bind DN 密码留空会保留原有机密。请勿在生产网络中启用 **Do not verify TLS certificate**。

## RADIUS

在 **Access → RADIUS → Add** 中输入名称、服务器 UDP 地址和端口（通常为 `1812`）、共享密钥、优先级、超时和默认角色。RADIUS 使用 UDP，不能替代受保护的传输：请勿通过不受信任的网络发送身份验证流量。

要分配角色，服务器必须在 `Access-Accept` 响应中返回 `Class` 或 `Filter-Id` 属性。在 **Class / Filter-Id → role** 中输入属性值和角色，以 `=` 分隔，每行一个映射：

```text
netconfig-admin=admin
netconfig-viewer=viewer
```

![RADIUS 连接表单以及属性到角色的映射](../images/access-radius.png)

保存后，请使用 **Test credentials**：检查会将指定的测试凭据发送到已保存的 RADIUS 服务器，不会更改本地账户。编辑时共享密钥留空会保留原有值。

## 登录顺序和 TOTP

在 **Access → Sign-in policy** 中启用允许的 **Local**、**LDAP** 和 **RADIUS** 方法，排列检查顺序并选择 **Save policy**。第一个成功的方法完成身份验证。各 LDAP 和 RADIUS 服务器的独立优先级在相应方法内应用。

![登录方法顺序和 TOTP 要求](../images/sign-in-policy.png)

每种方法都可以独立启用 **Require TOTP**。首次登录时，用户在身份验证器应用中扫描二维码并确认六位代码；后续登录只需要当前代码。在验证外部方法和备用管理员账户之前，请勿禁用本地登录。

## 设备和 Git 连接

优先使用 SSH 而非 Telnet：Telnet 传输凭据和命令输出时不加密。NetBox 或远程 Git 的 HTTP 以及禁用 TLS 验证仅适用于隔离实验环境。

**重要：**当前 Web UI 中，目标设备和 SSH 跳板机仅支持不验证 SSH 主机密钥的 `insecure` 模式。SSH 会加密连接，但不能防止设备冒充。此类连接仅可在受信任网络或隔离环境中使用；请勿将此模式描述为设备身份验证。

## 日志和备份

**Logs** 记录登录、管理更改、同步和轮询，不保存密码或令牌。所有角色均可读取日志。特定连接的错误更适合在设备运行详情中查看。

![应用程序和审计事件日志](../images/logs.png)

SQLite 归档包含敏感数据和加密机密，但不包含主密钥。恢复过程中的密钥要求请参阅[备份和恢复](backup-restore.md)。
