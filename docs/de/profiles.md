# Abfrageprofile

Profile sind editierbare Gerätetreiber.Sie definieren Befehle, Verbindungsaufforderungen, Stapelverarbeitung, Ersetzungen und optionales Tabellenparsen.Änderungen gelten für neue Umfragen, ohne dass NetConfig neu gestartet werden muss.Profilversionen bleiben erhalten.

## Befehle und Sitzungen

Jeder Befehl verfügt über eine stabile ID, einen CLI-Befehl, einen Ausgabedateinamen, ein Zeitlimit und ein erforderliches Flag.Ein fehlgeschlagener erforderlicher Befehl führt dazu, dass die Abfrage nicht erfolgreich ist.Verwenden Sie `commands_per_session`, um eine lange Befehlsliste auf mehrere Wiederverbindungen aufzuteilen.`0` führt alle Befehle in einer Verbindung aus.Konfigurieren Sie Verzögerung und maximale Sitzungen, um langsame Geräte zu schützen.

Erste Setup-Befehle werden nach der Anmeldung ausgeführt und bei jeder Verbindung aktiviert.Ihre Ausgabe wird nicht als Snapshot gespeichert.Beispielsweise können Cisco-Geräte `terminal length 0` verwenden.

## Interaktive CLI und aktivieren

Telnet verwendet die interaktive Engine.SSH verwendet eine einmalige Ausführung, es sei denn, eine Eingabeaufforderung oder ein Aktivierungsmodus ist konfiguriert. In diesem Fall wird eine PTY-Shell geöffnet.Eingabeaufforderungen verwenden reguläre Go-Ausdrücke:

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

Aktivierungskennwörter werden in verschlüsselten Anmeldeinformationsgruppen gespeichert, nicht im Profil.Sie werden in der konfigurierten Reihenfolge ausprobiert.

## Ersatz

Ersetzungsregeln maskieren Geheimnisse und entfernen flüchtige Werte vor dem Vergleich und der Speicherung.Die Regeln laufen von oben nach unten;Capture-Gruppen können mit `${1}` eingefügt werden.Verhindern Sie, dass Werte wie Betriebszeit, Zähler oder sich ändernde Zeitstempel zu falschen Konfigurationsänderungen führen.

## Ausgabeanalyse

Durch die optionale Nachbearbeitung können Zeilen gefiltert oder übersprungen, Zeilen aus benannten Regex-Gruppen erstellt, durch Trennzeichen getrennte Ausgaben geteilt oder Spalten mit fester Breite gelesen werden.Die letzte Operation muss eine Tabelle erzeugen.Die Rohausgabe bleibt auch dann erhalten, wenn die Analyse fehlschlägt.Parserfehler haben eine eigene Ergebniskategorie.

Verwenden Sie **Test**, um ein Gerät auszuwählen und das Profil auszuführen, ohne Betriebsläufe, Snapshots oder Git-Commits zu erstellen.Überprüfen Sie jeden Befehl und jede Sitzung, bevor Sie das Profil umfassend zuweisen.Siehe [Konfiguration](configuration.md).
