# Sicherheit

## Hauptschlüssel

NetConfig verschlüsselt Gerätepasswörter, Token und andere gespeicherte Geheimnisse mit AES-256-GCM. Der Hauptschlüssel ist 32 Byte lang und wird durch 64 Hexadezimalzeichen dargestellt. Bewahren Sie eine unabhängige geschützte Kopie auf: Sicherungsarchive enthalten den Schlüssel nicht, und ohne ihn können verschlüsselte Geheimnisse nicht wiederhergestellt werden.

Es stehen zwei Startmodi zur Verfügung:

- `file` — der Standardmodus. NetConfig liest einen vorhandenen Schlüssel aus `MASTER_KEY_FILE`, einem Container-Secret oder einer systemd-Credential und startet automatisch.
- `manual` — nach jedem Neustart bleibt der Dienst gesperrt, bis ein Administrator den Schlüssel im separaten Formular **Unlock secret storage** eingibt. Nach dem Entsperren ist weiterhin die normale Benutzeranmeldung erforderlich.

Der Modus wird unter **Settings → Security** ausgewählt und nach einem Neustart angewendet. Der aktuelle Schlüssel wird niemals angezeigt und durch diese Einstellung nicht geändert. Um vom manuellen in den Dateimodus zu wechseln, geben Sie den absoluten Pfad zu einer Datei mit demselben Schlüssel an: NetConfig prüft ihn vor dem Speichern.

![Quelle des Hauptschlüssels auswählen](../images/settings-security.png)

Setzen Sie für systemd den Eigentümer `root:root` und die Berechtigungen `0600` für die Schlüsseldatei. Verwenden Sie für einen Docker-Compose-Bind-Mount `0444`, damit der nicht privilegierte Container den Schlüssel lesen kann. Fügen Sie den Schlüssel nicht zu Git hinzu und bewahren Sie ihn nicht ausschließlich in einer Datenbanksicherung auf.

## HTTPS und Sitzungen

Für HTTPS leiten Sie einen Reverse-Proxy an den HTTP-Port `8080` von NetConfig weiter. TLS muss nicht innerhalb der Anwendung konfiguriert werden.

Der Reverse-Proxy muss den Standard-Header `X-Forwarded-Proto` senden. Bei dem Wert `https` setzt NetConfig automatisch das Flag `Secure` für das Session-Cookie; bei direktem HTTP wird das Flag nicht gesetzt, damit die Anmeldung auf einem isolierten Stand weiterhin funktioniert.

Sitzungen werden serverseitig gespeichert, laufen nach 12 Stunden ab und verwenden Cookies mit `HttpOnly` und `SameSite=Strict`. Das Abmelden beendet die Serversitzung.

## Lokale Benutzer und Rollen

Lokale Passwörter werden mit Argon2id gehasht; die Mindestlänge eines neuen Passworts beträgt 12 Zeichen. Unter **Access → Accounts** kann ein Administrator Benutzer erstellen, Rolle und Passwort ändern, Konten deaktivieren oder ausgewählte Benutzer löschen. Der Name eines vorhandenen Benutzers kann nicht bearbeitet werden. Ein leeres Feld **New password** behält das bisherige Passwort bei.

![Lokalen Benutzer bearbeiten](../images/change-password.png)

Verfügbare Rollen:

- `viewer` — Geräte, Verlauf, Snapshots, Suche, Protokolle und Statistiken;
- `operator` — Möglichkeiten von `viewer` und manuelle Abfrage über **Poll now**;
- `admin` — alle operativen Aktionen und Administration.

NetConfig verhindert das Löschen oder Deaktivieren des letzten aktiven Administrators sowie das Entziehen seiner Rolle. Stellen Sie vor Änderungen am eigenen Konto sicher, dass ein weiterer funktionsfähiger Administrator verbleibt.

## LDAP

Öffnen Sie **Access → LDAP → Add** und füllen Sie Folgendes aus:

- **Name** und **Priority** — Servername und Prüfungsreihenfolge; niedrigere Prioritäten werden früher geprüft;
- **URL** — `ldaps://server:636` für eine geschützte Verbindung oder `ldap://server:389` nur auf einem vertrauenswürdigen Stand;
- **Base DN** — Wurzel der Benutzersuche;
- **Bind DN** und **Bind DN password** — Dienstkonto für die Suche; ein leerer Bind DN ermöglicht anonymen Zugriff;
- **User filter** und **Username attribute** — Filter der Einträge und Attribut des Anmeldenamens;
- **Groups and roles** — vollständiger Gruppen-DN, `=` und die Rolle `admin`, `operator` oder `viewer`, eine Zuordnung pro Zeile;
- **Default role** — Rolle, wenn keine Gruppenzuordnung passt;
- **Synchronization interval, sec.** — Aktualisierungsintervall der lokalen Konten; `0` deaktiviert die automatische Synchronisierung;
- **Server participates in authentication chain** — aktiviert den Server, ohne seine Einstellungen zu löschen.

Beispiel für Gruppenzuordnungen:

```text
cn=netconfig-admins,ou=groups,dc=example,dc=local=admin
cn=netconfig-viewers,ou=groups,dc=example,dc=local=viewer
```

![LDAP-Verbindung und Zuordnung von Gruppen zu Rollen](../images/access-ldap.png)

**Test connection** prüft die im Formular eingegebenen Parameter und zeigt die Anzahl gefundener Benutzer. **Save server** speichert den Server. **Synchronize now** aktualisiert lokale Konten anhand gespeicherter LDAP-Server. Ein leeres Bind-DN-Passwort behält beim Bearbeiten das bisherige Geheimnis bei. Aktivieren Sie **Do not verify TLS certificate** nicht in einem Produktivnetz.

## RADIUS

Geben Sie unter **Access → RADIUS → Add** Name, UDP-Adresse und Port des Servers, üblicherweise `1812`, Shared Secret, Priorität, Timeout und Standardrolle an. RADIUS verwendet UDP und ersetzt keinen geschützten Transport: Übertragen Sie Authentifizierungsverkehr nicht über ein nicht vertrauenswürdiges Netzwerk.

Zur Rollenzuweisung muss der Server das Attribut `Class` oder `Filter-Id` in einer `Access-Accept`-Antwort zurückgeben. Geben Sie unter **Class / Filter-Id → role** den Attributwert und die Rolle durch `=` getrennt ein, eine Zuordnung pro Zeile:

```text
netconfig-admin=admin
netconfig-viewer=viewer
```

![RADIUS-Verbindung und Zuordnung von Attributen zu Rollen](../images/access-radius.png)

Verwenden Sie nach dem Speichern **Test credentials**: Die Prüfung sendet die angegebenen Test-Zugangsdaten an den gespeicherten RADIUS-Server und ändert das lokale Konto nicht. Ein leeres Shared Secret behält beim Bearbeiten den bisherigen Wert bei.

## Anmeldung und TOTP

Aktivieren Sie unter **Access → Sign-in policy** die zulässigen Methoden **Local**, **LDAP** und **RADIUS**, legen Sie deren Prüfungsreihenfolge fest und wählen Sie **Save policy**. Die erste erfolgreiche Methode schließt die Authentifizierung ab. Separate Prioritäten der LDAP- und RADIUS-Server gelten innerhalb der jeweiligen Methode.

![Reihenfolge der Anmeldemethoden und TOTP-Anforderungen](../images/sign-in-policy.png)

Für jede Methode kann **Require TOTP** unabhängig aktiviert werden. Bei der ersten Anmeldung scannt der Benutzer einen QR-Code in einer Authenticator-App und bestätigt einen sechsstelligen Code; später ist nur der aktuelle Code erforderlich. Deaktivieren Sie die lokale Anmeldung erst, nachdem die externe Methode und ein Reserve-Administratorkonto geprüft wurden.

## Verbindungen zu Geräten und Git

Bevorzugen Sie SSH gegenüber Telnet: Telnet überträgt Zugangsdaten und Befehlsausgaben unverschlüsselt. HTTP für NetBox oder Remote-Git sowie deaktivierte TLS-Prüfung sind nur für isolierte Stände vorgesehen.

**Wichtig:** In der aktuellen Weboberfläche ist für Zielgeräte und SSH-Jump-Hosts nur der Modus `insecure` ohne Prüfung des SSH-Hostschlüssels verfügbar. SSH verschlüsselt die Verbindung, schützt aber nicht vor Gerätetäuschung. Verwenden Sie solche Verbindungen nur in einem vertrauenswürdigen Netzwerk oder isolierten Stand; beschreiben Sie diesen Modus nicht als Authentifizierung des Geräts.

## Protokolle und Sicherungen

**Logs** erfasst Anmeldungen, administrative Änderungen, Synchronisierungen und Abfragen, ohne Passwörter oder Token zu speichern. Alle Rollen haben Lesezugriff auf die Protokolle. Fehler einer bestimmten Verbindung lassen sich besser in den Lauf-Details des Geräts untersuchen.

![Anwendungs- und Audit-Ereignisprotokoll](../images/logs.png)

SQLite-Archive enthalten vertrauliche Daten und verschlüsselte Geheimnisse, aber nicht den Hauptschlüssel. Die Anforderungen an den Schlüssel bei der Wiederherstellung beschreibt [Sichern und Wiederherstellen](backup-restore.md).
