# 网络配置文档

NetConfig 通过 SSH 和 Telnet 收集网络设备配置，存储轮询结果和状态，并将配置历史记录保存在 Git 中。

## 从这里开始

- [安装](installation.md) — 使用 Docker Compose 运行 NetConfig 并创建第一个管理员。
- [配置](configuration.md) — 库存源、凭据、连接规则、轮询和存储。
- [Security](security.md) — 主密钥模式、加密秘密、用户和 TLS。
- [备份和恢复](backup-restore.md) — SQLite 和 Git 档案及其一致性检查。
- [轮询配置文件](profiles.md) — 命令、批处理会话、提示、替换和输出解析。
- [开发](development.md) — 构建、测试和贡献。

## 了解投票结果

**收到数据**意味着当前收集已完成，即使配置未更改。**收到数据，检测到更改** 另外意味着已保存新的 Git 版本。**未收到所有数据**意味着某些命令失败。**无法检索数据**意味着未获得可用的结果。打开设备运行以获取命令结果、连接尝试和实际错误类别。

## 文档语言

[English](../en/index.md) · [Русский](../ru/index.md) · [Deutsch](../de/index.md) · [Español](../es/index.md) · [简体中文](../zh-CN/index.md)
