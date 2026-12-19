# Security Policy

## Reporting a Vulnerability

Report suspected NetConfig vulnerabilities through the GitHub issue tracker:

https://github.com/alex-rxtxnet/netconfig/issues

GitHub issues are public. Do not include real device credentials, master keys, access tokens, session tokens, production databases, collected configurations, or other sensitive data in a report. Use sanitized reproduction data and describe the affected version, impact, and reproduction steps.

## Supported Versions

Security fixes are provided for the latest published release. Include the exact `NETCONFIG_VERSION` or commit SHA when reporting an issue.

## Secret Exposure

If a master key or device credential has been exposed, revoke or replace it using your operational recovery procedure. Do not attach the secret to the issue.
