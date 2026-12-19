# 安装

## 要求

使用带有 Docker Engine 和 Docker Compose v2 的 Linux 主机。NetConfig 将持久状态存储在命名卷中。升级前请备份数据库和快照历史记录。

## Docker Compose 快速入门

Compose 会从 Docker Hub 拉取官方 `rxtxnet/netconfig:latest` 镜像。请创建唯一的本地主密钥；它不会提交到 Git 或包含在镜像中。

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

容器通过 8080 端口提供 Web UI 和 API，并以只读方式挂载 `master_key`。生产使用时，请将其放在 HTTPS 反向代理后面。

## 初始管理员

使用空卷时，Compose 会创建初始管理员 `admin/admin`。登录后请**立即更改此密码**。

要选择其他初始凭据，请在首次使用空数据库启动前同时设置 `NETCONFIG_BOOTSTRAP_ADMIN` 和 `NETCONFIG_BOOTSTRAP_PASSWORD`。这些变量绝不会重置现有用户或数据库。

`netconfig-database` 和 `netconfig-snapshots` 卷会保留应用程序数据。请备份两个卷和 `master_key`：丢失密钥后将无法恢复加密凭据。

## 升级

保留相同的主密钥和持久卷。要固定特定版本而不是 `latest`，请在拉取前设置 `NETCONFIG_VERSION`：

```bash
export NETCONFIG_VERSION=v0.1.0
docker compose pull
docker compose up -d
```

## 本地开发

NetConfig 需要 Go 1.26 或更高版本、Git 和 Node.js 22 来构建 Web UI。参见[开发](development.md)。下一步：[配置](configuration.md)。
