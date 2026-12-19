# Polling profiles

Profiles are editable device drivers. They define commands, connection prompts, batching, replacements and optional table parsing. Changes apply to new polls without restarting NetConfig. Profile versions are retained.

## Commands and sessions

Each command has a stable ID, CLI command, output filename, timeout and required flag. A failed required command makes the poll unsuccessful. Use `commands_per_session` to split a long command list across reconnections; `0` executes all commands in one connection. Configure delay and maximum sessions to protect slow devices.

Initial setup commands run after sign-in and enable on every connection. Their output is not saved as a snapshot. For example, Cisco devices may use `terminal length 0`.

## Interactive CLI and enable

Telnet uses the interactive engine. SSH uses one-shot execution unless a prompt or enable mode is configured, in which case it opens a PTY shell. Prompts use Go regular expressions:

```yaml
prompt: '[>#]\s*$'
login_prompt: '(?i)(login|username):\s*$'
password_prompt: '(?i)password:\s*$'
setup_commands:
  - terminal length 0
enable:
  enabled: true
  command: enable
  credential_id: network-enable
```

Enable passwords are stored in encrypted credential groups, not in the profile. They are tried in the configured order.

## Replacements

Replacement rules mask secrets and remove volatile values before comparison and storage. Rules run from top to bottom; capture groups can be inserted with `${1}`. Prevent values such as uptime, counters or changing timestamps from creating false configuration changes.

## Output parsing

Optional post-processing can filter or skip lines, produce rows from named regex groups, split delimited output or read fixed-width columns. The last operation must produce a table. Raw output is preserved even when parsing fails. Parser errors have their own result category.

Use **Test** to select a device and execute the profile without creating operational runs, snapshots or Git commits. Review every command and session before assigning the profile widely. See [Configuration](configuration.md).
