# Development

## Stack

The backend uses Go, GORM, SQLite and go-git. The Web UI uses React, TypeScript, Vite and shadcn/ui. Device drivers are declarative YAML profiles rather than custom Python or Expect programs.

## Backend checks

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Tests must use only committed fixtures. Do not commit real credentials, master keys, production databases, inventory or collected snapshots.

## Web UI checks

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

The five locale files must have identical key paths and interpolation placeholders. Documentation has the same seven files for every language. Relative links and translated heading anchors are validated.

## Adding a device family

Start by copying a profile under **Profiles**. Adjust prompt patterns, setup commands, enable behavior and commands. Set `commands_per_session`, delay and maximum sessions for devices that cannot return a long output in one request. Add replacements for volatile or sensitive values and configure parsing only when a table view is needed.

Test against a real isolated device. A successful generic SSH test does not prove that a vendor profile works. Preserve raw output and add representative sanitized fixtures for parsers.

## Contribution workflow

Use focused changes with tests. Run all checks before submitting. Keep public documentation free of internal addresses, credentials and deployment metadata. See [Polling profiles](profiles.md) and [Configuration](configuration.md).
