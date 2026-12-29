<p align="center"><img src="docs/logo.svg" width="76" alt=""></p>
<h1 align="center">Boardr</h1>
<p align="center">Startseite fürs Homelab: Dienste als Kacheln, mit Status, Widgets und Suche.</p>

<p align="center">

[![prüfen](https://github.com/Dschonas04/boardr/actions/workflows/pruefen.yml/badge.svg)](https://github.com/Dschonas04/boardr/actions/workflows/pruefen.yml)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8)](https://go.dev)
[![PostgreSQL 17](https://img.shields.io/badge/PostgreSQL-17-4169E1)](https://www.postgresql.org)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-blue.svg)](LICENSE)

</p>

![Board](docs/board.png)

## Was es kann

| Bereich | Funktionen |
|---|---|
| Boards | mehrere Boards als Reiter, Gruppen, sichtbar für alle oder nur für bestimmte Gruppen |
| Anordnen | ziehen oder mit den Pfeiltasten schieben, auch zwischen Gruppen |
| Status | HTTP, `tcp://host:port`, `ping://host`, Antwortzeit, Verfügbarkeit über 24 Stunden |
| Suche | Taste `/`, über alle sichtbaren Boards, auf Wunsch direkt in Diensten |
| Widgets | Proxmox, Prometheus, Pi-hole 6, Home Assistant, Wetter, Kalender |
| Übernahme | Boards, Abschnitte und App-Kacheln aus Homarrs `db.sqlite` |

## Starten

```bash
cp .env.beispiel .env            # Kennwort für die Datenbank eintragen
docker compose up -d --build
docker compose logs boardr       # Link mit Einrichtungscode
```

Boardr läuft unter `http://<host>:8390`. Das erste Konto aus dem Link verwaltet
die App. Wer nur OIDC benutzt, trägt den Admin in `BOARDR_ADMIN` ein.

## Widgets mit Geheimnis

Tokens stehen in der `.env`, nie in der Datenbank. Im Widget steht nur der Name:

```bash
BOARDR_WIDGET_PVE=benutzer@pve!boardr=...
BOARDR_WIDGET_PVE_ZIEL=https://pve.example:8006
```

`_ZIEL` ist Pflicht und der einzige Host, der das Token bekommt. Das Wetter
kommt von open-meteo.com, dorthin geht die auf zwei Stellen gerundete Position.

## Boards je Gruppe

Beim Board stehen die Gruppen mit Komma. Verglichen wird mit dem Claim `groups`
des Anbieters. Keycloak schickt ihn erst mit einem Mapper "Group Membership" am
Client. Admins sehen alle Boards.

## Grenzen

* Kalender rechnen Serien mit FREQ, INTERVAL, COUNT, UNTIL, BYDAY und BYMONTHDAY aus. Bei selteneren Regeln (etwa BYSETPOS) steht nur der erste Termin.
* Ping geht über IPv4 und braucht `net.ipv4.ping_group_range` (in Docker gesetzt).
* Symbole brauchen https, hochgeladene Homarr-Bilder werden zum Buchstaben.

## Entwickeln

```bash
go run .
go test ./...
# mit Datenbank; sie wird geleert, der Name muss mit pruef beginnen
BOARDR_TEST_DB=postgres://.../pruef_boardr go test ./...
```

Go 1.27, PostgreSQL 17. Das Schema steht in `schema.sql`.

## Fertiges Image

`ghcr.io/dschonas04/boardr` gibt es für amd64 und arm64, Tags `latest`, `0.1` und die
volle Version. In `docker-compose.yml` steht dann `image: ghcr.io/dschonas04/boardr:0.1`
statt `build: .`.

## Lizenz

MIT, siehe [LICENSE](LICENSE).
