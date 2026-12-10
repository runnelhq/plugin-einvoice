# plugin-einvoice – E-Rechnungen für Runnel

Offizielles [Runnel](https://github.com/runnelhq/runnel)-Plugin für elektronische Rechnungen nach EN 16931:
XRechnung, ZUGFeRD/Factur-X und Peppol BIS Billing in den XML-Syntaxen CII und UBL – lesen und prüfen in Workflows und
Pipelines, mit denselben Feldnamen für beide Syntaxen. Gebaut mit dem [Go-SDK](https://github.com/runnelhq/sdk-go).
Es arbeitet nur lokal mit der XML – nichts wird gesendet, es braucht keine Connection.

> **In Entwicklung.** Dieses Repository enthält bisher nur das Grundgerüst; die Bausteine kommen Schritt für Schritt
> nach dem [Plan](docs/PLAN.md) (Issues E1 bis E7). Ein Release gibt es noch nicht.

| | |
|---|---|
| Namensraum | `einvoice` |
| Actions (geplant) | `einvoice.detect`, `einvoice.read`, `einvoice.check`, später `einvoice.view`, `einvoice.write` |
| Transforms (geplant) | `einvoice.lines`, `einvoice.taxes` |
| Runnel | ab 1.0 (`requires: ">=1.0"`) |
| Lizenz | MIT |

**Nur XML:** Das Plugin liest die XML der Rechnung, egal woher sie kommt (Datei, Text aus einem vorherigen Schritt).
Bei ZUGFeRD/Factur-X steckt die XML in einer PDF/A-3; ein Schritt davor holt sie heraus (`pdf.attachments` aus
`plugin-pdf`).

## Installieren

Das Plugin ist ein Ordner `einvoice/` mit der Datei `einvoice.plugin.yaml` in einem Runnel-Projekt; wo der Ordner liegt,
ist frei, Vorschlag ist `plugins/`. Runnel startet es erst, wenn es auf dem Rechner für dieses Projekt freigegeben ist.
Beispiel unter Windows mit dem Projekt `D:\flows`:

**1. Archiv laden und prüfen.** Von den [Releases](https://github.com/runnelhq/plugin-einvoice/releases) das Archiv
für das System laden, dazu `SHA256SUMS`:

| System | Archiv |
|---|---|
| Windows (x64) | `runnel-plugin-einvoice_<version>_windows_amd64.zip` |
| Linux (x64) | `runnel-plugin-einvoice_<version>_linux_amd64.zip` |

```powershell
Get-FileHash .\runnel-plugin-einvoice_0.1.0_windows_amd64.zip -Algorithm SHA256
# muss mit der Zeile in SHA256SUMS übereinstimmen
```

Die Herkunft prüft zusätzlich
`gh attestation verify runnel-plugin-einvoice_0.1.0_windows_amd64.zip --repo runnelhq/plugin-einvoice`. Zu jedem
Archiv gibt es eine SBOM (`.cdx.json`, CycloneDX).

**2. In das Projekt entpacken,** sodass `plugins/einvoice/einvoice.plugin.yaml` entsteht:

```powershell
Expand-Archive .\runnel-plugin-einvoice_0.1.0_windows_amd64.zip -DestinationPath D:\flows\plugins
```

**3. Freigeben:**

```powershell
runnel plugins trust D:\flows --plugin einvoice
```

Läuft Runnel als Windows-Dienst, zusätzlich mit `--service` in einer Konsole „Als Administrator“.

**4. Prüfen:** `runnel plugins D:\flows` zeigt das Plugin als `trusted` mit seinen Typen.

**Update:** den Ordner `plugins/einvoice/` durch den Inhalt des neuen Archivs ersetzen und erneut
`runnel plugins trust` ausführen. **Entfernen:** `runnel plugins untrust D:\flows --plugin einvoice`, dann den Ordner
löschen.

## Sicherheit

Rechnungen kommen von außen und sind nicht vertrauenswürdig. Das Plugin öffnet keine Netzverbindung, lädt keine
Schemas nach und löst keine externen Entitäten auf (kein XXE); XML mit `<!DOCTYPE>` lehnt es ab. Größe, Tiefe und
Anzahl der Elemente und Positionen sind begrenzt; jeder Parser hat ein Fuzz-Ziel. Die Prüfung von `einvoice.check`
ist ausdrücklich **vereinfacht**; die amtliche Prüfung mit Schematron (KoSIT-Validator, Java) ruft man bei Bedarf über
`shell.run` auf.

## Entwickeln

| Zweck | Befehl |
|---|---|
| Bauen | `make build` → `bin/einvoice` |
| Tests (mit Race-Detector) | `make test` |
| Tests gegen Runnel | `make runnel-test RUNNEL_BIN=../runnel/bin/runnel` |
| Lint (golangci-lint v2.15.0) | `make lint` (ohne passendes golangci-lint: `make bin/tools/golangci-lint lint GOLANGCI_LINT=bin/tools/golangci-lint`) |
| Fuzzing | `make fuzz FUZZTIME=1m` (alle Ziele `Fuzz…` aller Pakete) |
| Benchmarks | `make bench` |
| Release-Archive | `make dist` → `dist/*.zip` mit erzeugten `THIRD_PARTY_NOTICES`, je Archiv eine SBOM (`*.cdx.json`) und `dist/SHA256SUMS`; scheitert, wenn eine Abhängigkeit keine oder keine erlaubte Lizenz hat (MIT, BSD-2/3-Clause, Apache-2.0, ISC) |
| Lizenzhinweise ansehen | `make notices` |
| Release veröffentlichen | `version` in `einvoice.plugin.yaml` und `main.go` erhöhen, mergen, dann Tag `v<version>` pushen oder den Workflow „Release“ auf `main` mit der Version starten |

Von Hand im Projekt testen: `make build`, dann `bin/einvoice` mit `einvoice.plugin.yaml` nach `plugins/einvoice/`
kopieren und `runnel plugins trust`.

Regeln: [AGENTS.md](https://github.com/runnelhq/runnel/blob/main/AGENTS.md) und
[docs/dev/PLUGINS.md](https://github.com/runnelhq/runnel/blob/main/docs/dev/PLUGINS.md) von Runnel gelten sinngemäß
(Code und Meldungen englisch, Doku deutsch; ein Schritt je PR; Fuzz-Ziel für jeden Parser). Plan und Entscheidungen:
[docs/PLAN.md](docs/PLAN.md). Änderungen stehen in [CHANGELOG.md](CHANGELOG.md).
