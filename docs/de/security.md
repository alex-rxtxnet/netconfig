# Sicherheit

## Hauptschlüssel

NetConfig verschlüsselt Gerätepasswörter, Token und andere gespeicherte Geheimnisse mit AES-256-GCM.Der 32-Byte-Hauptschlüssel wird durch 64 Hexadezimalzeichen dargestellt.Behalten Sie eine unabhängige geschützte Kopie: Backups enthalten nicht den Hauptschlüssel und verschlüsselte Geheimnisse können ohne ihn nicht wiederhergestellt werden.

Es stehen zwei Startmodi zur Verfügung:

- `file` liest einen vorhandenen Schlüssel aus `MASTER_KEY_FILE`, einem Containergeheimnis oder einem Systemd-Zugangsdatensatz und startet automatisch.Dies ist der Standardmodus.
– `manual` lässt den Dienst nach jedem Neustart gesperrt, bis ein Administrator den Schlüssel in das anfängliche Web-UI-Formular eingibt.Das Entschlüsseln von Geheimnissen ersetzt nicht die Benutzerauthentifizierung.

Wählen Sie unter **Einstellungen → Sicherheit** den nächsten Modus aus.Ein Neustart ist erforderlich.Der aktuelle Schlüssel wird nie angezeigt.Um vom manuellen in den Dateimodus zu wechseln, stellen Sie die Datei bereit, die denselben Schlüssel enthält.NetConfig führt eine Überprüfung des gespeicherten Schlüssels durch, bevor die Einstellung übernommen wird.

Setzen Sie für systemd den Eigentümer `root:root` und die Berechtigungen `0600` für die Schlüsseldatei.Verwenden Sie für den Docker-Compose-Bind-Mount die Berechtigungen `0444`, damit der nicht privilegierte Container sie lesen kann.Übertragen Sie den Schlüssel nicht an Git.Ein Reverse-Proxy mit HTTPS liegt in der Verantwortung des Administrators für die Bereitstellung und wird vor der Eingabe von Anmeldeinformationen oder eines Hauptschlüssels dringend empfohlen.

## Benutzer und Rollen

Lokale Passwörter werden mit Argon2id gehasht.Sitzungen sind serverseitig, laufen nach 12 Stunden ab und verwenden `HttpOnly`- und `SameSite=Strict`-Cookies.Aktivieren Sie sichere Cookies, wenn Sie HTTPS verwenden.

Die Rollen sind `viewer` für Lesezugriff, `operator` für Lesezugriff und manuelle Abfrage und `admin` für Konfiguration, Inventar und Benutzerverwaltung.LDAP- und RADIUS-Server können an einer geordneten Authentifizierungskette teilnehmen.Gruppen- oder Attributzuordnungen weisen Rollen zu;optionales TOTP wird pro Methode konfiguriert.

## Geräteverbindungen

Bevorzugen Sie SSH mit verifizierten Hostschlüsseln.Telnet, unsichere Hostschlüsselprüfungen, HTTP und deaktivierte TLS-Überprüfung sind nur für isolierte Testumgebungen gedacht.Die Jump-Host-Überprüfung wird getrennt von der Zielgeräteüberprüfung konfiguriert.

Audit-Protokolle zeichnen Anmeldungen, Konfigurationsänderungen und Abfrageaktivitäten auf, ohne Passwörter oder Token zu speichern.Die wichtigsten Anforderungen während der Wiederherstellung finden Sie unter [Sichern und Wiederherstellen] (backup-restore.md).
