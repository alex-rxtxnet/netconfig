# 首次登录和密码更改

## 登录

在 Docker 主机上打开 `http://localhost:8080`，或打开管理员提供的 HTTPS 地址。输入用户名和密码，然后选择 **Sign in**。

![NetConfig 登录表单](../../images/login.png)

新 Docker 安装默认使用 `admin/admin`。这些凭据仅在数据库为空时创建，不会重置现有安装。

## 更改初始密码

打开 **Access → Accounts**，选择 `admin` 所在行。在 **New password** 中输入唯一密码，保持 **Account active** 已启用，然后选择 **Save user**。密码最小长度为 12 个字符。

![更改管理员密码](../../images/change-password.png)

使用新密码重新登录。请勿将设备密码或主密钥用作管理员密码。用户角色和外部身份验证请参阅[安全](../security.md)。

初始配置需要四个对象：设备凭据、轮询配置文件、设备清单源和分配规则。
