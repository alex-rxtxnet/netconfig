# Konfiguration

Die meisten Laufzeiteinstellungen werden von einem Administrator in der Web-Benutzeroberfläche verwaltet.Änderungen werden versioniert und geprüft.Gerätegeheimnisse werden von der API nach dem Speichern niemals zurückgegeben.

## Inventarquellen

Öffnen Sie **Quellen** und konfigurieren Sie CSV, PostgreSQL oder NetBox.Vorschau der Quelle vor der Synchronisierung.Jede Quelle besitzt nur ihre eigenen Datensätze;Eine fehlgeschlagene oder unvollständige Synchronisierung ersetzt keinen gültigen Bestand.

CSV-Pfade beziehen sich auf den NetConfig-Server oder -Container, nicht auf den Computer des Administrators.SQL-Quellen akzeptieren eine schreibgeschützte `SELECT`- oder `WITH`-Abfrage.NetBox verwendet paginierte Gerätelesevorgänge und ein schreibgeschütztes Token.Verwenden Sie HTTPS außerhalb isolierter Labore.

Konfigurieren Sie für jede Quelle die Feldzuordnung, einen optionalen Tagesplan und die Richtlinie für fehlende Geräte.Durch die Deaktivierung der Abfrage bleibt der Konfigurationsverlauf erhalten.

## Anmeldeinformationen und Zuweisungsregeln

Erstellen Sie eine Anmeldedatengruppe mit dem Benutzernamen und dem Kennwort des Geräts.Wenn ein privilegierter Modus erforderlich ist, erstellen Sie eine geordnete Gruppe mit Aktivierungskennwort.Erstellen Sie dann eine Zuweisungsregel, die Quelle, Anbieter und Modell abgleicht und Folgendes auswählt:

- ein Umfrageprofil;
- eine Berechtigungsgruppe;
- eine geordnete Liste von SSH-, Telnet- oder SSH-via-jump-host-Methoden und -Ports;
- eine Regelpriorität.Niedrigere Werte werden zuerst ausgeführt und die erste übereinstimmende Regel gewinnt.

Aktivieren Sie die Abfrage neuer und zurückgegebener Geräte in der Quellrichtlinie und führen Sie dann eine Synchronisierung durch.Das Inventar bleibt schreibgeschützt;Zuweisungen werden durch Regeln geändert.

## Polling-Ausführung

Konfigurieren Sie unter **Einstellungen** gleichzeitige Geräte, Verbindungszeitlimit, Gesamtlaufzeitlimit und Wiederholungsversuche.Der globale Tagesplan fragt aktive Geräte ab, synchronisiert jedoch keine Quellen.Quellzeitpläne werden separat konfiguriert.

Ein Gerät kann keine überlappenden Umfragen haben.Lange Befehlslisten können durch das Profil in mehrere Sitzungen aufgeteilt werden.

## Speicher und Remote-Git

Die SQLite-Datenbank speichert Inventar, Benutzer, Einstellungen und Laufstatistiken.Das Git-Verzeichnis speichert rohe und verarbeitete Snapshots mit Versionsverlauf.Vorhandene Dateien werden bei Pfadänderungen nicht automatisch verschoben;ein Neustart ist erforderlich.

Optionale Remote-Git-Pushes erfolgen nach neuen lokalen Commits.Bei einem Remotefehler wird der lokale Snapshot nicht verworfen.Konfigurieren Sie Repository-URL, Zweig und verschlüsselte SSH- oder HTTP-Anmeldeinformationen.

## Schnittstellensprache

Unter **Einstellungen** sind Englisch, Russisch, Deutsch, Spanisch und vereinfachtes Chinesisch verfügbar.Die ausgewählte Sprache gilt für alle Benutzer.Siehe [Sicherheit](security.md) und [Abfrageprofile](profiles.md).
