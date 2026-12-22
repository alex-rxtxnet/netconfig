# 备份和恢复

NetConfig 使用两个独立的存储：

- SQLite — 设备清单、用户、设置和轮询统计信息；
- Git — 快照文件和配置更改历史记录。

在 **Settings → Storage** 中，选择 **Download SQLite backup** 和 **Download Git backup**。浏览器会下载两个独立的归档。它们在临时目录中创建，不会保留在服务器上。没有自动备份计划或轮换机制。

![下载归档以及恢复 SQLite 和 Git](../images/settings-backup.png)

SQLite 归档包含敏感数据和加密机密，因此请安全存储。两个归档均不包含主密钥：请单独保存主密钥。

## 一致性备份

进行定期备份时，请以尽可能短的时间间隔下载 SQLite 和 Git 归档，并记录 NetConfig 版本。将原始主密钥单独存放在受保护的位置。远程 Git 不能替代 SQLite 备份。

## 恢复

恢复仅替换所选组件，不会自动创建保护副本。请先下载当前归档。上传归档的最大大小为 512 MiB，其类型必须与所选存储匹配。

1. 停止当前操作，并等待正在进行的轮询完成。
2. 在 **Configuration and statistics (SQLite)** 或 **Snapshot history (Git)** 区域中，选择 **Choose archive** 并选择相应文件。
3. 通过 **Restore SQLite** 或 **Restore Git** 确认替换。NetConfig 会验证归档以及 SQLite 完整性或 Git 存储库，替换所选存储并重新启动服务。
4. 等待服务恢复可用并重新登录。如果启用手动模式，请先使用原始密钥解锁存储。
5. 检查 **SQLite and Git consistency after restore** 报告：其中列出仅存在于 SQLite 或仅存在于 Git 中的设备 ID。系统不会自动修正不一致。
6. 检查用户、设置、最近运行、快照查看和手动轮询。

恢复本身不会验证 SQLite 归档是否属于当前主密钥。启动时，NetConfig 会验证安装密钥；错误的密钥无法解锁机密。即使成功启动，也请检查设备连接和外部服务。如果密钥丢失，现有加密机密将无法解密；仅恢复配置文件不能找回这些机密。

## 升级之前

备份两个组件、保留卷并记录镜像标签。依赖恢复功能之前，请先在隔离环境中测试。确认运行、身份验证、历史记录和轮询均正常之前，不要删除先前的安装。

请参阅[安装](installation.md)和[安全](security.md)。
