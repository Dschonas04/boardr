# Änderungen

## Unveröffentlicht

- Kalender-Widget zeigt Serientermine, samt Ausnahmen, verschobenen und abgesagten Wiederholungen.
- Baukasten 0.14.1: gemeinsames Designsystem. Labels sind normaler Text mit einem kleinen farbigen Zeichen davor, Meldungen neutral mit Strich links. Keine bunte Schrift mehr.
- Verwalten: Reiter für Boards, Widgets und Homarr. Je Board eine Karte, Name, Reihenfolge und Sichtbarkeit stehen unter „Bearbeiten“.
- Kachel und Widget: Felder nach Themen geordnet, Hilfetexte unter dem Feld.
- Fehler behoben: Auf der Board-Seite waren die Symbole der Seitenleiste zu groß.

## 0.1.0

- Aussehen wie Nexora: warmes Hellgrau, helle Seitenleiste, runde Ecken. Schwarz bleibt der Akzent, die Linien-Symbole bleiben. Grauweiß, Reinweiß und Dunkel sind wieder wählbar.
- Anmeldung, eigene Konten und die Sperre der Verwaltung kommen aus dem gemeinsamen Baustein github.com/Dschonas04/baukasten (sso), nicht mehr als eigene Kopie.
- Aussehen und Bedienung wie Nexora: Seitenleiste links (einklappen mit Strg+\, Breite ziehen), Grundton grau, weiß oder dunkel und Akzentfarbe im Kontomenü.
- Anordnen per Ziehen oder Tastatur, Boards je Gruppe, Ping, Suche über alle Boards und in Diensten.
- Widgets für Proxmox, Prometheus, Pi-hole, Home Assistant, Wetter und Kalender.
- Übernahme aus Homarr.
- Sicherheit: Die SSO-Einstellung hat einen Leser für Prüfung und Speichern und lehnt Unlesbares ab.
- Doppelte id im Seitengerüst behoben.
- Sicherheit: Die Sperre der Verwaltung wartet weder auf den Browser noch auf den Anbieter und hat eine Zeitgrenze.
- Sicherheit: Änderungen an Konten, Rollen und Anmeldung laufen nacheinander, Prüfung und Schreiben unter einer Sperre.
- Sicherheit: Mit einem Konto enden seine Rechte; geprüft wird erst, wenn die Anfrage vollständig da ist.
- Sicherheit: Admin wird man nur mit dem Einrichtungscode oder über `BOARDR_ADMIN`, nicht durch die erste Anmeldung. Kennungen von eigenen Konten und SSO sind getrennt.
- Oberfläche überarbeitet: Kopfzeile, Tabellen und Felder am Handy, Anmeldeseite in den Farben der App.
- Logo auf der Anmeldeseite wird wieder ausgeliefert, der Hinweis zur Ersteinrichtung stimmt.
- Sicherheit: Anmeldung, Konten und Verwaltung nur noch für Admins.
- Boards, Gruppen und Kacheln aus der Datenbank, Verwaltung im Browser (anlegen, umbenennen, ordnen, löschen).
- Statusprüfung im Hintergrund jede Minute: HTTP (unter 500 gilt als erreichbar) oder tcp://host:port, Antwortzeit, Verfügbarkeit über 24 Stunden, Verlauf 7 Tage. Die Ansicht lädt den Zustand alle 30 Sekunden nach.
- Suche über alle Kacheln, Taste `/`, Enter öffnet den ersten Treffer.
- Anmeldung über Keycloak (OIDC) oder eigene Konten; ohne Einrichtung führt jeder Weg zum ersten Konto, die App ist nie offen.
- Grundgerüst: Server mit Startseite, /healthz und /api/version, Schemaentwurf, Docker, Prüfung in GitHub Actions.
