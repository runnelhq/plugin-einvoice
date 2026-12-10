# plugin-einvoice – E-Rechnungen für Runnel

Offizielles [Runnel](https://github.com/runnelhq/runnel)-Plugin für elektronische Rechnungen nach EN 16931:
XRechnung, ZUGFeRD/Factur-X und Peppol BIS Billing in den XML-Syntaxen CII und UBL – lesen und prüfen in Workflows und
Pipelines, mit denselben Feldnamen für beide Syntaxen. Gebaut mit dem [Go-SDK](https://github.com/runnelhq/sdk-go).
Es arbeitet nur lokal mit der XML – nichts wird gesendet, es braucht keine Connection.

> **Stand 0.1.0:** lesen und prüfen – `einvoice.detect`, `einvoice.read`, `einvoice.check`, `einvoice.lines` und
> `einvoice.taxes`. Ansicht (`einvoice.view`) und Erzeugen (`einvoice.write`) folgen nach dem [Plan](docs/PLAN.md)
> (E6, E7). Ein vollständiges Beispiel liegt in [`examples/eingangsrechnungen`](examples/eingangsrechnungen/README.md):
> Ordner lesen, prüfen, in SQLite ablegen, bei Fehlern eine Mail.

| | |
|---|---|
| Namensraum | `einvoice` |
| Actions | `einvoice.detect`, `einvoice.read`, `einvoice.check`; später `einvoice.view`, `einvoice.write` |
| Transforms | `einvoice.lines`, `einvoice.taxes` |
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

## Eingabe

Alle Actions lesen die XML aus genau einer Quelle:

| Feld | Inhalt |
|---|---|
| `path` | Datei, relativ zum Projektordner (oder absolut, auch UNC) |
| `xml` | die XML als Text, z. B. aus `results.<id>.output` eines vorherigen Schritts |
| `maxSize` | größtes Dokument in Bytes, Standard 10 MiB, höchstens 100 MiB |

Abgelehnt werden mit klarer Meldung: PDF statt XML (Hinweis auf `pdf.attachments`), UTF-16 und andere Kodierungen als
UTF-8 (ein BOM ist erlaubt), nicht wohlgeformtes XML, `<!DOCTYPE>`, zu große oder zu tief verschachtelte Dokumente.

## Actions

### `einvoice.detect` – Format erkennen

Sagt, was für eine E-Rechnung ein XML-Dokument ist: Syntax (CII oder UBL), Dokument (Rechnung oder Gutschrift),
Standard, Profil und Version. Unbekanntes wird klar gemeldet statt still falsch gelesen.

```yaml
- id: detect
  type: einvoice.detect
  with:
    path: ${FILE}
    failOnUnsupported: true   # Standard false: Ergebnis mit supported false und Grund in error
```

Ergebnis (`results.detect.output`):

```json
{"supported": true, "eInvoice": true, "syntax": "CII", "document": "Invoice", "typeCode": "380",
 "standard": "XRechnung", "profile": "XRECHNUNG", "version": "3.0", "extension": false,
 "specification": "urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0",
 "businessProcess": "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0", "warnings": [], "error": ""}
```

| Standard | `profile` | `version` | Hinweis |
|---|---|---|---|
| XRechnung | `XRECHNUNG` | aus der Kennung, z. B. `3.0` | ältere (z. B. 2.3) und neuere als 3.0 mit Warnung; `extension: true` für die Extension der KoSIT |
| ZUGFeRD/Factur-X | `MINIMUM`, `BASICWL`, `BASIC`, `EN16931`, `EXTENDED` | `2.0` bei ZUGFeRD 2.0, sonst leer (steht ab 2.1 nicht in der XML) | `MINIMUM` und `BASICWL` sind keine E-Rechnung (`eInvoice: false`, Warnung); bei `EXTENDED` liest das Plugin nur die Felder der EN 16931 |
| Peppol BIS Billing | `PEPPOL` | z. B. `3.0` | |
| andere Spezifikation nach EN 16931 | `EN16931` | leer | Warnung: wird als EN 16931 gelesen |

`supported` ist `false` (Grund in `error`) für ZUGFeRD 1.0, andere Versionen von CII als D16B, Dokumente ohne oder mit
unbekannter Kennung der Spezifikation (BT-24) und andere XML-Dokumente (z. B. eine Bestellung).

### `einvoice.read` – Rechnung lesen

Liest den Kopf einer E-Rechnung mit den Begriffen der EN 16931: Nummer, Daten, Referenzen, Verkäufer und Käufer,
Zahlung, Nachlässe und Zuschläge, Steuern und Summen – mit denselben Namen für CII und UBL. Die Positionen liefert
der Transform `einvoice.lines`; hier steht nur ihre Anzahl.

```yaml
- id: read
  type: einvoice.read
  with:
    path: ${FILE}
    failOnUnsupported: true
    amounts: text             # Standard; number: Beträge als Zahl
```

Auszug aus dem Ergebnis (`results.read.output`):

```json
{"number": "RE-2026-0001", "date": "2026-12-01", "typeCode": "380", "currency": "EUR", "dueDate": "2026-12-31",
 "buyerReference": "04011000-12345-03", "orderReference": "4711",
 "seller": {"name": "Muster GmbH", "vatId": "DE123456789", "taxNumber": "123/456/789",
            "address": {"line1": "Hauptstr. 1", "city": "Berlin", "postalCode": "10115", "country": "DE"}, …},
 "buyer": {…},
 "payment": {"meansCode": "58", "reference": "RE-2026-0001", "iban": "DE02120300000000202051", "bic": "BYLADEM1001",
             "accounts": […], "discounts": [{"days": "14", "percent": "2.00", "base": ""}], …},
 "totals": {"lineTotal": "1000.00", "net": "1000.00", "tax": "190.00", "gross": "1190.00", "due": "1190.00", …},
 "taxes": [{"category": "S", "rate": "19.00", "base": "1000.00", "amount": "190.00", …}],
 "lineCount": 3,
 "format": {"supported": true, "syntax": "CII", "profile": "XRECHNUNG", "version": "3.0", …}}
```

- **Felder:** alle Begriffe des Kopfs der EN 16931 (BT-1 bis BT-121 ohne Positionen und Anhänge); die vollständige
  Liste mit BT-Nummern steht in der Hilfe des Editors (Referenz der Action). Fehlt ein Wert in der Rechnung, ist das
  Feld leer (`""`, Listen `[]`).
- **Beträge, Mengen, Prozente** stehen standardmäßig als Text, genau wie in der Rechnung (`"1190.00"`); in Ausdrücken
  mit `decimal()` weiterrechnen. Mit `amounts: number` kommen sie als Zahl (leere als `null`); dabei kann Runnel
  beim Rechnen runden.
- **Daten** als `YYYY-MM-DD` (CII schreibt `YYYYMMDD`).
- **CII und UBL** ergeben dieselben Felder; ein Test vergleicht alle Paare der Testsuite der KoSIT. Notizen der
  XRechnung in UBL (`#AAI#Text`) werden in `subject` und `text` zerlegt; die Gläubiger-ID (BT-90, in UBL eine Kennung
  des Verkäufers mit Schema `SEPA`) steht in `payment.directDebit.creditorId`.
- **Skonto:** Zahlungsbedingungen in der Syntax der XRechnung (`#SKONTO#TAGE=14#PROZENT=2.00#`) stehen zusätzlich
  zerlegt in `payment.discounts`.
- **Nicht unterstützte Dokumente** (siehe `einvoice.detect`): ohne `failOnUnsupported` ein Ergebnis mit leeren Feldern
  und `format.supported: false`.

### `einvoice.check` – Rechnung prüfen

Prüft eine E-Rechnung gegen die Geschäftsregeln der EN 16931 – **vereinfacht**, ohne Schematron und ohne Java. Wo
das Plugin dieselbe Regel prüft wie die amtliche Prüfung, trägt die Meldung dieselbe ID (`BR-CO-15`, `BR-S-08` …);
so lässt sie sich nachschlagen und mit dem KoSIT-Validator vergleichen. Eigene Formatprüfungen beginnen mit `EINV-`.

```yaml
- id: check
  type: einvoice.check
  with:
    path: ${FILE}
    failOnInvalid: false      # true: die Action schlägt bei Fehlern fehl
    rules: all                # errors: nur Fehler melden
```

```json
{"valid": false, "errors": 1, "warnings": 0, "simplified": true, "number": "RE-2026-0001",
 "messages": [{"rule": "BR-CO-15", "severity": "error", "term": "BT-112", "path": "totals.gross",
               "text": "totals.gross is 1190.01, but net + tax is 1190.00"}],
 "format": {"supported": true, "syntax": "UBL", "profile": "XRECHNUNG", …}}
```

- **Geprüft:** Pflichtangaben (`BR-01` bis `BR-65`), Codelisten (`BR-CL-*`: Rechnungsart, Währung, Länder,
  Zahlungsmittel, Steuerkategorien, Gründe für Nachlässe und Zuschläge, Befreiungsgründe, Einheiten, Schemata von
  Kennungen und elektronischen Adressen; Herkunft der Werte in [internal/codelist](internal/codelist/README.md)), Summen und Steuern (`BR-CO-10` bis `BR-CO-18`,
  gerundet wie die amtlichen Regeln, Steuerbeträge mit der Toleranz von 1), Regeln je Steuerkategorie (S, Z, E, AE,
  K, G, O, L, M: `BR-S-*`, `BR-Z-*` …), höchstens zwei Nachkommastellen (`BR-DEC-*`), Dezimalzahlen mit Punkt
  (`EINV-DECIMAL`) und gültige Daten (`EINV-DATE`). Schwere `warning` haben Regeln, die die amtliche Prüfung als
  Warnung führt; sie machen eine Rechnung nicht ungültig.
- **`path`** zeigt auf das Feld im Ergebnis von `einvoice.read` (`lines[0]` ist die erste Position, wie bei
  `einvoice.lines`).
- **Je Profil:** XRechnung zusätzlich mit den Regeln der KoSIT (`BR-DE-1` bis `BR-DE-31`: Leitweg-ID, Kontakt und
  Anschrift, Zahlungsangaben passend zum Zahlungsmittel, Skonto-Syntax, IBAN-Prüfziffern als Warnung) und bei der
  Extension den Unterpositionen (`BR-DEX-02`, `BR-DEX-03`). MINIMUM und BASIC WL sind keine E-Rechnung: ein Fehler
  `EINV-PROFILE`, sonst nichts. EXTENDED wird wie EN 16931 geprüft, mit einer Warnung `EINV-PROFILE`.
- **Noch nicht geprüft:** Währung an jedem einzelnen Betrag (`BR-CL-03`), Drittzahlungen der Extension
  (`BR-DEX-09` … `14`), Anhänge, Regeln von Peppol. Leere XML-Elemente (z. B. `<cac:PayeeParty/>` ohne Inhalt) gelten
  als nicht vorhanden; die amtliche Prüfung meldet dort teils eine Regel mehr.
- **Nicht unterstützte Dokumente** ergeben `valid: false` mit einem Fehler `EINV-FORMAT` (mit `failOnUnsupported`
  schlägt die Action fehl).
- Alle gültigen Beispiele der Testsuite der KoSIT ergeben `valid: true`. Für die amtliche Prüfung bleibt der
  KoSIT-Validator maßgeblich (z. B. über `shell.run`).

## Transforms

### `einvoice.lines` – Positionen

Liest die Rechnung, die jeder Datensatz nennt, und gibt je Position (BG-25) einen Datensatz weiter – für CII und UBL
mit denselben Feldern. Typisch hinter `file.list`:

```yaml
transforms:
  - id: files
    type: file.list
    with:
      folder: eingang
      pattern: "*.xml"
  - id: lines
    type: einvoice.lines
    with:
      field: path              # Feld mit dem Pfad der Rechnung
      # content: xml           # das Feld enthält die XML selbst
      # keepInput: false       # nur die Felder der Rechnung weitergeben
      # prefix: inv_           # vor die neuen Feldnamen, gegen Kollisionen
  - id: out
    type: csv.output
    with:
      path: positionen.csv
links:
  - { from: files, to: lines }
  - { from: lines, to: out }
  - { from: lines, to: fehler, type: error }   # optional, siehe unten
```

Felder je Position (neben denen des eingehenden Datensatzes): `invoiceNumber`, `invoiceDate`, `currency`, `lineId`,
`parentLineId` (Unterpositionen der XRechnung), `itemName`, `description`, `sellerItemId`, `buyerItemId`,
`standardId`, `quantity`, `unit`, `netPrice`, `grossPrice`, `priceDiscount`, `baseQuantity`, `baseUnit`,
`lineAmount`, `taxCategory`, `taxRate`, `orderLineRef`, `accountingRef`, `periodStart`, `periodEnd`, `note`,
`objectId`, `originCountry`. Beträge, Mengen und Sätze haben den Typ `decimal` (exakt), Daten den Typ `date`; fehlende
Werte sind leer (`null`). Der Editor kennt die Felder schon vor dem Lauf (`transform.init`) und meldet Kollisionen mit
Feldern des Eingangs.

### `einvoice.taxes` – Umsatzsteuer

Wie `einvoice.lines`, aber je Eintrag der Aufschlüsselung der Umsatzsteuer (BG-23) ein Datensatz: `invoiceNumber`,
`invoiceDate`, `currency`, `category`, `rate`, `base`, `amount`, `exemptionReason`, `exemptionCode`.

**Fehler:** Kann die Rechnung eines Datensatzes nicht gelesen werden (Feld leer, Datei fehlt oder zu groß, PDF, kein
wohlgeformtes XML, keine unterstützte E-Rechnung, Betrag keine Dezimalzahl), geht der Datensatz mit `_error` und
`_errorField` auf den Fehler-Link; ohne Fehler-Link hält die Pipeline an. Die übrigen Rechnungen laufen weiter.

**Leistung:** etwa 1 ms je Rechnung (Beispiel der KoSIT mit Unterpositionen, ein Kern, `make bench`). Bei vielen
Rechnungen lassen sich mit `copies:` in der Pipeline mehrere Kopien des Transforms parallel betreiben.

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
