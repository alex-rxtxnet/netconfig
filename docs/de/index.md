# NetConfig-Dokumentation

NetConfig sammelt Netzwerkgerätekonfigurationen über SSH und Telnet, speichert Abfrageergebnisse und Status und speichert den Konfigurationsverlauf in Git.

## Beginnen Sie hier

- [Installation](installation.md) – Führen Sie NetConfig mit Docker Compose aus und erstellen Sie den ersten Administrator.
- [Konfiguration](configuration.md) – Inventarquellen, Anmeldeinformationen, Verbindungsregeln, Abfrage und Speicherung.
- [Sicherheit](security.md) – Hauptschlüsselmodi, verschlüsselte Geheimnisse, Benutzer und TLS.
- [Sichern und Wiederherstellen](backup-restore.md) – SQLite- und Git-Archive und ihre Konsistenzprüfungen.
- [Abfrageprofile](profiles.md) – Befehle, Batch-Sitzungen, Eingabeaufforderungen, Ersetzungen und Ausgabeanalyse.
- [Entwicklung](development.md) – erstellen, testen und beitragen.

## Umfrageergebnisse verstehen

**Empfangene Daten** bedeuten, dass die aktuelle Erfassung abgeschlossen ist, auch wenn die Konfiguration unverändert bleibt.**Daten empfangen, Änderungen erkannt** bedeutet zusätzlich, dass eine neue Git-Version gespeichert wurde.**Nicht alle Daten empfangen** bedeutet, dass einige Befehle fehlgeschlagen sind.**Daten konnten nicht abgerufen werden** bedeutet, dass kein verwertbares Ergebnis erhalten wurde.Öffnen Sie den Gerätelauf für Befehlsergebnisse, Verbindungsversuche und die tatsächliche Fehlerkategorie.

## Dokumentationssprachen

[Englisch](../en/index.md) · [Русский](../ru/index.md) · [Deutsch](../de/index.md) · [Español](../es/index.md) · [简体中文](../zh-CN/index.md)
