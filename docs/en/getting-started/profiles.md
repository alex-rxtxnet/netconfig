# Polling profiles

Profiles are editable device drivers. They are created and changed through forms under **Profiles**, and active versions are stored in the NetConfig database. Separate YAML files for device configuration are not required.

A profile defines commands, CLI prompts, batched execution, replacements and optional table parsing. Changes apply to new polls without restarting NetConfig. Profile versions are retained.

## Creating a profile

Open **Profiles → New profile**. Enter a permanent identifier in **New profile ID** and a readable name in **Name**. The identifier is then used in device assignment rules.

Each command has a stable identifier, CLI command, output filename, timeout and required flag. A required-command failure makes the poll unsuccessful. **Commands per session** splits a long command list across several connections; `0` runs all commands in one connection. **Delay between sessions** and **Maximum sessions** protect slow devices.

Commands under **Initial session commands** run after sign-in on every connection. Their output is not saved as a snapshot. For example, Cisco devices can use `terminal length 0`.

## MikroTik RouterOS profile example

This example shows how to complete the form for one specific device. Commands and prompts differ for other platforms.

Enter `mikrotik-routeros` in **New profile ID** and `MikroTik RouterOS` in **Name**. Keep **Commands per session** at `0` to run all commands in one connection. In the first command row, set:

- **ID**: `config`;
- **Command**: `export compact`;
- **File**: `config.txt`;
- **Timeout**: `60s`;
- **Required**: enabled.

![MikroTik RouterOS profile form](../../images/profile-mikrotik.png)

Enable **Interactive CLI** so NetConfig waits for the RouterOS prompt before sending the command. In **CLI prompt (regex)**, enter:

```text
\[[^\]\r\n]+@[^\]\r\n]+\] > $
```

This expression matches prompts such as `[netconfig@MikroTik] >`. Leave initial session commands empty for this example. Choose **Test** to check the profile, then **Save**.

## Interactive CLI and enable

Telnet uses the interactive mechanism. SSH executes commands individually unless an interactive prompt or enable is configured; in those cases, a PTY shell is opened. **CLI prompt (regex)**, **Login prompt** and **Password prompt** use Go RE2 regular expressions. The optional **Continue prompt after connection** field defines an additional prompt to handle before executing commands.

For devices with a privileged mode, enable **Enter privileged enable mode**, enter the transition command, such as `enable`, and select a group under **Enable password group**. Enable passwords are stored in encrypted credential groups, not in the profile. They are tried in the configured order.

## Replacements

Rules on the **Replacements** tab mask secrets and remove volatile values before comparison and storage. Rules apply from top to bottom; capture groups are inserted using `${1}`. Values such as uptime, counters and changing timestamps must not create false configuration changes.

## Output parsing

Optional post-processing can filter or skip lines, create rows from named regular-expression groups, split output by delimiters or read fixed-width columns. The final operation must produce a table. Raw output is preserved even if parsing fails. Parser errors have a separate result category.

Use **Test** to select a device and check the profile without creating operational runs, snapshots or Git commits. Review every command and session before assigning the profile to a large number of devices.
