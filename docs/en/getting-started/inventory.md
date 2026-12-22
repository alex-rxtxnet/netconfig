# Inventory source and assignment rule

## Adding an inventory source

Create a CSV file on the NetConfig server or inside its container. For example:

```csv
external_id,hostname,address,vendor,model
chr-lab,Lab MikroTik CHR,192.0.2.10,MikroTik,CHR
```

The address `192.0.2.10` is for documentation only. Replace it with your test device address. NetConfig must be able to read the file.

Open **Sources → Add source**. Enter `lab-inventory` in **ID**, `Lab inventory` in **Name**, select **CSV file** in **Type** and enter the server-side file path. On the **Field mapping** tab, map **External ID**, **Device name**, **IP address**, **Vendor** and **Model** to the CSV column names.

![CSV source field mapping](../../images/source-device.png)

On the **Schedule** tab, leave **Enable new devices** and **Enable returning devices** enabled. Choose **Save**, then **Preview**. Preview saves and synchronizes the source, then opens the imported inventory. Correct any reported column or permission errors before continuing.

## Adding an assignment rule

Open **Assignment rules → Add** and complete:

- **Rule ID**: `lab-mikrotik`;
- **Scope**: `Lab inventory`;
- **Vendor from source**: `MikroTik`;
- **Comma-separated models**: leave empty for any model or enter `CHR`;
- **Polling command profile**: `mikrotik-routeros`;
- **Credential group**: `Lab devices`.

Keep **SSH** and port `22` under **Connection methods**. Save the rule and synchronize the source again to apply the assignment.

![MikroTik connection rule over SSH](../../images/assignment-rule.png)

Rules with lower priority values are evaluated first. The first matching rule applies. Select **SSH via jump host** only after configuring an intermediate server.

In the current Web UI, SSH connections are created without host-key verification. This is acceptable for the isolated stand described here, but does not confirm device authenticity. Limitations and recommendations are provided in [Security](../security.md).
