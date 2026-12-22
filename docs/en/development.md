# Development

## Technology stack

The backend uses Go, GORM, SQLite and go-git. The Web UI uses React, TypeScript, Vite and shadcn/ui. Device drivers are versioned polling profiles edited through the Web UI rather than separate Python or Expect programs.

## Backend checks

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Tests use only committed fixtures. Do not provide real credentials, master keys, production databases, inventory or collected snapshots.

## Web UI checks

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

The five locale files must have identical key paths and interpolation placeholders. Documentation contains the same thirteen files for every language. Relative links and translated heading anchors are checked automatically.

## Adding a device family

Start by copying a profile under **Profiles**. Configure prompt patterns, initial session commands and enable behavior. Set **Commands per session**, **Delay between sessions** and **Maximum sessions** for devices that cannot return long output in one request. Add replacements for volatile or sensitive values. Configure output parsing only when a table view is needed.

Test the profile on a real isolated device. A successful generic SSH test does not prove that a vendor profile works. Preserve raw output and add representative sanitized fixtures for parsers.

## Contribution workflow

Make small, focused changes with tests. Run all checks before submitting. Public documentation must not contain internal addresses, credentials or deployment metadata.

See [Polling profiles](getting-started/profiles.md) and [Configuration](configuration.md).
