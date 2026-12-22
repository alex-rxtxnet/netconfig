# 设备清单源和分配规则

## 添加设备清单源

在 NetConfig 服务器或其容器内创建 CSV 文件。例如：

```csv
external_id,hostname,address,vendor,model
chr-lab,Lab MikroTik CHR,192.0.2.10,MikroTik,CHR
```

地址 `192.0.2.10` 仅用于文档。请将其替换为测试设备的地址。NetConfig 必须能够读取该文件。

打开 **Sources → Add source**。在 **ID** 中输入 `lab-inventory`，在 **Name** 中输入 `Lab inventory`，在 **Type** 中选择 **CSV file**，并输入服务器上的文件路径。在 **Field mapping** 选项卡中，将 **External ID**、**Device name**、**IP address**、**Vendor** 和 **Model** 映射到 CSV 列名。

![CSV 源字段映射](../../images/source-device.png)

在 **Schedule** 选项卡中，保持 **Enable new devices** 和 **Enable returning devices** 已启用。选择 **Save**，然后选择 **Preview**。预览会保存并同步源，然后打开导入的设备清单。继续之前，请更正所有列或权限错误。

## 添加分配规则

打开 **Assignment rules → Add** 并填写：

- **Rule ID**：`lab-mikrotik`；
- **Scope**：`Lab inventory`；
- **Vendor from source**：`MikroTik`；
- **Comma-separated models**：留空以匹配任何型号，或输入 `CHR`；
- **Polling command profile**：`mikrotik-routeros`；
- **Credential group**：`Lab devices`。

在 **Connection methods** 中保留 **SSH** 和端口 `22`。保存规则并再次同步源，以应用分配。

![通过 SSH 连接 MikroTik 的规则](../../images/assignment-rule.png)

优先级数值越小，越先检查。应用第一条匹配规则。只有在配置中间服务器后，才选择 **SSH via jump host**。

在当前 Web UI 中，SSH 连接在创建时不验证主机密钥。对于本文所述的隔离环境这是可以接受的，但不能确认设备的真实性。限制和建议请参阅[安全](../security.md)。
