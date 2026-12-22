# 安装

## 要求

安装需要 Linux 和 Docker Compose。NetConfig 将持久状态存储在命名卷中。升级前，请为数据库和快照历史记录创建[备份](backup-restore.md)。

## 安装

Docker Compose 会从 Docker Hub 拉取官方 `rxtxnet/netconfig:latest` 镜像。请创建唯一的本地主密钥；它不会进入 Git 或镜像。

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

## 首次登录

在 Docker 主机上打开 `http://localhost:8080`，或从您的网络打开 `http://<服务器地址>:8080`。Docker Compose 以只读方式挂载 `master_key`，并使用持久卷 `netconfig-database` 和 `netconfig-snapshots`。

数据库为空时，Docker Compose 会创建初始管理员 `admin/admin`。请登录并按照[快速入门指南](getting-started.md)**立即更改此密码**。

要设置其他初始凭据，请在首次启动前于项目目录中创建 `.env` 文件：

```dotenv
NETCONFIG_BOOTSTRAP_ADMIN=admin
NETCONFIG_BOOTSTRAP_PASSWORD=XXXXXXX
```

将 `XXXXXXX` 替换为您自己的唯一密码。两个变量必须一起设置。它们仅适用于空数据库，绝不会重置现有用户。请勿公开 `.env`。

## HTTPS

要使用 HTTPS，只需将反向代理指向 NetConfig 的 HTTP 端口 `8080`。无需在应用程序内配置 TLS 或其他变量。反向代理必须传递标准标头 `X-Forwarded-Proto`；当其值为 `https` 时，NetConfig 会自动为会话 cookie 设置 `Secure` 标志。

## 主密钥和数据

请备份两个存储，并单独保存 `master_key`：密钥丢失后无法恢复加密凭据。请勿将 `master_key` 和 `.env` 添加到 Git。

下一步：[快速入门](getting-started.md)和[配置](configuration.md)。
