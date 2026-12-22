# Entwicklung

## Technologie-Stack

Das Backend verwendet Go, GORM, SQLite und go-git. Die Weboberfläche verwendet React, TypeScript, Vite und shadcn/ui. Gerätetreiber sind versionierte Abfrageprofile, die über die Weboberfläche bearbeitet werden, und keine separaten Python- oder Expect-Programme.

## Backend-Prüfungen

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Tests verwenden ausschließlich festgeschriebene Fixtures. Übergeben Sie keine echten Zugangsdaten, Hauptschlüssel, Produktionsdatenbanken, Inventare oder erfassten Snapshots.

## Prüfungen der Weboberfläche

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

Die fünf Gebietsschemadateien müssen identische Schlüsselpfade und Interpolationsplatzhalter haben. Die Dokumentation enthält für jede Sprache dieselben dreizehn Dateien. Relative Links und übersetzte Überschriftenanker werden automatisch geprüft.

## Hinzufügen einer Gerätefamilie

Kopieren Sie zunächst ein Profil unter **Profiles**. Konfigurieren Sie Prompt-Muster, initiale Sitzungsbefehle und Enable-Verhalten. Legen Sie **Commands per session**, **Delay between sessions** und **Maximum sessions** für Geräte fest, die lange Ausgaben nicht in einer Anfrage liefern können. Fügen Sie Ersetzungen für veränderliche oder vertrauliche Werte hinzu. Konfigurieren Sie die Ausgabeanalyse nur, wenn eine Tabellenansicht benötigt wird.

Testen Sie das Profil auf einem echten isolierten Gerät. Ein erfolgreicher allgemeiner SSH-Test beweist nicht, dass ein Herstellerprofil funktioniert. Bewahren Sie die Rohausgabe auf und fügen Sie repräsentative, bereinigte Fixtures für Parser hinzu.

## Beitragsworkflow

Nehmen Sie kleine, gezielte Änderungen mit Tests vor. Führen Sie vor dem Übermitteln alle Prüfungen aus. Die öffentliche Dokumentation darf keine internen Adressen, Zugangsdaten oder Deployment-Metadaten enthalten.

Siehe [Abfrageprofile](getting-started/profiles.md) und [Konfiguration](configuration.md).
