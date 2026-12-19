# Entwicklung

## Stapel

Das Backend nutzt Go, GORM, SQLite und go-git.Die Web-Benutzeroberfläche verwendet React, TypeScript, Vite und shadcn/ui.Gerätetreiber sind deklarative YAML-Profile und keine benutzerdefinierten Python- oder Expect-Programme.

## Backend-Prüfungen

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Tests dürfen nur festgeschriebene Fixtures verwenden.Geben Sie keine echten Anmeldeinformationen, Hauptschlüssel, Produktionsdatenbanken, Inventar oder gesammelten Snapshots weiter.

## Web-UI-Prüfungen

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

Die fünf Gebietsschemadateien müssen identische Schlüsselpfade und Interpolationsplatzhalter haben.Die Dokumentation enthält für jede Sprache die gleichen sieben Dateien.Relative Links und übersetzte Überschriftenanker werden validiert.

## Hinzufügen einer Gerätefamilie

Kopieren Sie zunächst ein Profil unter **Profile**.Passen Sie Eingabeaufforderungsmuster an, richten Sie Befehle ein, aktivieren Sie Verhalten und Befehle.Legen Sie `commands_per_session`, Verzögerung und maximale Sitzungen für Geräte fest, die keine lange Ausgabe in einer Anfrage zurückgeben können.Fügen Sie Ersetzungen für flüchtige oder sensible Werte hinzu und konfigurieren Sie die Analyse nur, wenn eine Tabellenansicht erforderlich ist.

Testen Sie mit einem echten isolierten Gerät.Ein erfolgreicher generischer SSH-Test beweist nicht, dass ein Anbieterprofil funktioniert.Behalten Sie die Rohausgabe bei und fügen Sie repräsentative, bereinigte Fixtures für Parser hinzu.

## Beitragsworkflow

Nutzen Sie gezielte Änderungen mit Tests.Führen Sie vor dem Absenden alle Prüfungen durch.Halten Sie die öffentliche Dokumentation frei von internen Adressen, Anmeldeinformationen und Bereitstellungsmetadaten.Siehe [Abfrageprofile](profiles.md) und [Konfiguration](configuration.md).
