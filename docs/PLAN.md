# Plan: `plugin-einvoice` (P18)

Stand 2026-12-10. Grundlage: [PLUGINS-ROADMAP.md, Abschnitt E-Rechnungen](https://github.com/runnelhq/runnel/blob/main/docs/PLUGINS-ROADMAP.md#e-rechnungen-plugin-einvoice)
(P18, P70–P75), [docs/dev/PLUGINS.md](https://github.com/runnelhq/runnel/blob/main/docs/dev/PLUGINS.md) (Protokoll,
Ablage, Freigabe, Release), [AGENTS.md](https://github.com/runnelhq/runnel/blob/main/AGENTS.md) von Runnel (gilt
sinngemäß), die SDKs [`sdk-go`](https://github.com/runnelhq/sdk-go) v0.4.0 und
[`sdk-rust`](https://github.com/runnelhq/sdk-rust) v0.1.0 sowie die Plugins
[`plugin-iban`](https://github.com/runnelhq/plugin-iban) (Go) und [`plugin-faker`](https://github.com/runnelhq/plugin-faker)
(Rust) als Vorlagen.

## 1. Ziel und Abgrenzung

E-Rechnungen (XRechnung, ZUGFeRD/Factur-X, Peppol BIS) in Runnel-Workflows **lesen und prüfen**, später als Ansicht
ausgeben und schreiben – mit einheitlichen Feldnamen nach EN 16931, egal ob die Rechnung als CII oder UBL kommt.

| Gehört dazu | Gehört nicht dazu |
|---|---|
| Format, Syntax, Profil und Version erkennen (P70) | XML aus einer ZUGFeRD-PDF holen: `pdf.attachments` (P52 in `plugin-pdf`) |
| Kopf, Positionen und Steuern lesen (P71, P72) | Buchen, Freigabe-Abläufe, Bestellabgleich, DATEV-Export (Workflows aus vorhandenen Bausteinen bzw. P14) |
| Vereinfachte Prüfung ohne Java (P73) | Amtliche Prüfung mit Schematron (KoSIT-Validator, Java; über `shell.run`) |
| Lesbare Ansicht als HTML (P74) | PDF der Ansicht selbst erzeugen: `pdf.render` (P62) |
| Später: XRechnung schreiben (P75) | PDF/A-3 mit angehängter XML erzeugen: zusammen mit P13 |

**Warum nicht `xml.input`:** zwei Syntaxen (CII, UBL) mit völlig verschiedenen Pfaden, viele Namensräume, mehrere
Profile mit unterschiedlichen Pflichtfeldern; jeder Anwender müsste Dutzende Pfade pflegen.

## 2. Gesammelte Rahmenbedingungen

### Runnel und Plugin-Protokoll

- Plugin = eigenes Programm, JSON-RPC 2.0 über stdin/stdout, eine Nachricht je Zeile, **höchstens 16 MiB je
  Nachricht** (gilt auch für `output` von Actions → Grenze für Ansicht und Positionen beachten).
- Ablage im Projekt: `plugins/einvoice/einvoice.plugin.yaml` (Name = Dateiname, ADR 0032), `namespace: einvoice`,
  `executable` je Betriebssystem, `requires: ">=1.0"`.
- Methoden: `initialize`, `describe` (Actions, Transforms mit `init`/`detectFields`, Referenz `outputs`, `records`,
  `errors`, `limits`), `action.execute`, Transforms als Strom (`transform.open/batch/emit/end/closed`, Kredite mit
  `$/ack`), `$/cancelRequest`, `shutdown`. Das SDK übernimmt all das.
- Context jedes Aufrufs enthält `projectDir`; relative Pfade gelten relativ zum Projektordner (ADR 0020).
- Feldtypen in Pipelines: `string`, `int`, `decimal` (als exakter Text), `float`, `bool`, `date`, `datetime`, `json`.
  Runnel rechnet Geld intern mit `shopspring/decimal` (ADR 0007).
- Freigabe je Rechner und Projekt über den Hash des Plugin-Ordners; das Plugin hat die Rechte von Runnel.
- Runnel steht aktuell bei `v0.1.0-alpha.13` + Unveröffentlichtes; die Roadmap empfiehlt neue Plugins **nach 1.0**
  (Ausnahme bereits beschlossen: `plugin-pdf`, runnel#567 „Start vor 1.0“). → entschieden: Start jetzt (10.1).

### Regeln aus AGENTS.md (sinngemäß für das Plugin)

- Code, Kommentare, Meldungen und Texte im Plugin **englisch**; Doku, README, CHANGELOG, Commits, PRs **deutsch**.
- Commit/PR-Titel `<Schritt>: <Inhalt>` (hier z. B. `E1: Format erkennen (P70)`).
- Ein Schritt = ein PR, ≤ ca. 800 Zeilen Produktivcode; lauffähig nach jedem PR; Doku und CHANGELOG im selben PR.
- Neuer Parser → Fuzz-Ziel im selben PR; Pfade mit Last je Datensatz → Benchmark.
- Abhängigkeiten nur MIT-kompatibel (ADR 0004: MIT, BSD-2/3, Apache-2.0, ISC), fest gepinnt, im PR begründet.
- Oberfläche (hier: die HTML-Ansicht P74) erst als **Mockup** mit den Design-Tokens, eigener PR, dann Umsetzung.
- Kein Vorgriff: nur, was der Schritt verlangt; Nicht-Unterstütztes klar melden.

### Infrastruktur aus den bestehenden Plugins (übernehmen)

`Makefile` (build, test, lint, fuzz, bench, dist, notices, runnel-test), `.golangci.yml` (gocognit 20, dupl 100,
gosec …), CI (Lint Linux+Windows, Tests auf Ubuntu und Windows, Test gegen Runnel `main`, govulncheck, wöchentliches
Fuzzing, `make dist`), Release-Workflow mit Herkunftsnachweis, `scripts/dist.sh` (Archiv
`runnel-plugin-einvoice_<version>_<os>_<arch>.zip`, SBOM CycloneDX, `SHA256SUMS`, `THIRD_PARTY_NOTICES` mit
Lizenzprüfung), Test der Versionsgleichheit `einvoice.plugin.yaml` ↔ `main.go`, `runneltest.CheckReference`.

## 3. Fachlicher Hintergrund

### Pflichten in Deutschland

- Seit 01.01.2025 müssen Unternehmen E-Rechnungen (B2B) **empfangen** können.
- **Senden**: ab 01.01.2027 Pflicht für Unternehmen mit mehr als 800.000 € Vorjahresumsatz, ab 01.01.2028 für alle.
- Als E-Rechnung gilt nur ein strukturiertes Format nach EN 16931 (XRechnung, ZUGFeRD ab Profil EN 16931/BASIC;
  **MINIMUM und BASIC WL sind keine E-Rechnung** im Sinne des UStG, sondern Buchungshilfen) → `detect` und `check`
  müssen das ausdrücklich melden.

### Formate, Syntaxen, Profile

| Form | Syntax | Erkennung (Wurzel bzw. Kennung) |
|---|---|---|
| XRechnung (CII) | UN/CEFACT CII D16B | `rsm:CrossIndustryInvoice`, `ram:GuidelineSpecifiedDocumentContextParameter/ram:ID` = `urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0` (ggf. `#conformant#…extension…`) |
| XRechnung (UBL) | UBL 2.1 | `Invoice` bzw. `CreditNote` (`urn:oasis:names:specification:ubl:schema:xsd:Invoice-2` / `CreditNote-2`), `cbc:CustomizationID` wie oben |
| ZUGFeRD 2.x / Factur-X 1.0x | CII | `urn:factur-x.eu:1p0:minimum`, `…:basicwl`, `urn:cen.eu:en16931:2017#compliant#urn:factur-x.eu:1p0:basic`, `urn:cen.eu:en16931:2017`, `urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended` |
| Peppol BIS Billing 3.0 | UBL | `urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0` |
| ZUGFeRD 1.0 (alt) | CII-Vorläufer | Namensraum `urn:ferd:CrossIndustryDocument:invoice:1p0` → klar als **nicht unterstützt** melden |

- Aktueller Stand: **XRechnung 3.0.2** (KoSIT-Bundle 2026); **XRechnung 4.0** ist angekündigt, final voraussichtlich
  2027 → Kennungen nicht fest verdrahten, sondern als Tabelle mit Version; unbekannte Versionen derselben Familie mit
  Warnung lesen, ganz Unbekanntes ablehnen.
- ZUGFeRD-Versionen (2.3, 2.5 …) unterscheiden sich in der Kennung kaum; die Version steht nicht immer im XML.
  Genaue Kennungen und Versionen bei der Umsetzung von E1 gegen die aktuellen Spezifikationen (FeRD, KoSIT) prüfen.
- Gutschrift: UBL eigene Wurzel `CreditNote`; CII über `rsm:ExchangedDocument/ram:TypeCode` (380 Rechnung, 381
  Gutschrift, 384 Korrektur, 389 Selbstfakturierung, 875/876/877 Teilrechnungen, 326 …) → Feld `typeCode` und `kind`.

### Semantisches Modell EN 16931 (Auszug für P71/P72)

| Bereich | Begriffe (BT/BG) |
|---|---|
| Kopf | BT-1 Nummer, BT-2 Datum, BT-3 Art, BT-5 Währung, BT-9 Fälligkeit, BT-10 Käuferreferenz/Leitweg-ID, BT-13 Bestellnummer, BT-12 Vertrag, BT-25 vorherige Rechnung, BG-1 Bemerkungen, BG-14 Leistungszeitraum, BT-72 Lieferdatum |
| Verkäufer BG-4 | BT-27 Name, BT-29 Kennung, BT-30 Register, BT-31 USt-IdNr., BT-32 Steuernummer, BG-5 Adresse, BG-6 Kontakt |
| Käufer BG-7 | BT-44 Name, BT-46 Kennung, BT-48 USt-IdNr., BG-8 Adresse |
| Zahlung BG-16 | BT-81 Zahlungsart, BT-83 Verwendungszweck, BT-84 IBAN, BT-86 BIC, BT-20 Zahlungsbedingungen (Skonto als Text, XRechnung-Syntax `#SKONTO#TAGE=…#PROZENT=…#`), BG-19 Lastschrift |
| Summen BG-22 | BT-106 Summe Positionen, BT-107 Nachlässe, BT-108 Zuschläge, BT-109 netto, BT-110 Steuer, BT-112 brutto, BT-113 angezahlt, BT-114 Rundung, BT-115 zu zahlen |
| Steuern BG-23 | BT-116 Basis, BT-117 Betrag, BT-118 Kategorie, BT-119 Satz, BT-120/121 Befreiungsgrund |
| Positionen BG-25 | BT-126 Nr., BT-129 Menge, BT-130 Einheit, BT-131 Betrag, BT-146 Preis, BT-149 Basismenge, BT-151/152 Steuerkategorie/-satz, BT-153 Name, BT-155 Artikelnr. Verkäufer, BT-157 GTIN |

Pflege als eine Tabelle im Code (BT-Nummer → Feldname im Output → Pfad CII → Pfad UBL), aus der Leser, Referenz-Doku
und Prüfmeldungen gespeist werden. Das macht CII und UBL gleich und hält die Doku aktuell.

### Prüfregeln (für P73)

Offizielle Regeln: EN 16931 (`BR-01` … `BR-65`, `BR-CO-*`, je Steuerkategorie `BR-S-*`, `BR-Z-*`, `BR-E-*`,
`BR-AE-*`, `BR-IC-*`, `BR-G-*`, `BR-O-*`, `BR-DEC-*`) und XRechnung (`BR-DE-*`, z. B. Leitweg-ID, Kontakt des
Verkäufers, Zahlungsangaben). Ein großer Teil davon ist ohne Schematron nachbaubar (Pflichtfelder, Summen,
Codelisten, Dezimalstellen). Das Plugin nutzt **dieselben Regel-IDs**, wo es dieselbe Regel prüft – so kann man sie
nachschlagen und mit dem KoSIT-Validator vergleichen –, und nennt die Prüfung ausdrücklich „simplified“.

### Testdaten

| Quelle | Inhalt | Lizenz (vor Übernahme prüfen) |
|---|---|---|
| [itplr-kosit/xrechnung-testsuite](https://github.com/itplr-kosit/xrechnung-testsuite) | XRechnung CII und UBL, gültig, viele Fachfälle | Apache-2.0 (laut Repo) |
| [itplr-kosit/validator-configuration-xrechnung](https://github.com/itplr-kosit/validator-configuration-xrechnung) | Schematron, Referenz für Regeln und Meldungen | Apache-2.0 (laut Repo) |
| ConnectingEurope eInvoicing-EN16931 | Schematron und Beispiele EN 16931 | EUPL-1.2 → nur als Referenz, nicht ins Repo |
| FeRD ZUGFeRD-Paket | Beispiele je Profil | eigene Bedingungen → klären |
| Selbst erzeugt | Minimale Fälle, Fehlerfälle, Grenzen, Fuzz-Korpus | MIT (eigene) |

## 4. Wahl der Programmiersprache

| Kriterium | Go (`sdk-go`) | Rust (`sdk-rust`) |
|---|---|---|
| XML lesen | `encoding/xml` (Standardbibliothek), Namensräume, Strom; **löst keine externen Entitäten auf** (kein XXE ohne Zutun) | `quick-xml`/`roxmltree`, schnell, ebenfalls ohne externe Entitäten |
| Geldbeträge exakt | `shopspring/decimal` (MIT) – **dieselbe Bibliothek wie Runnel** | `rust_decimal` (MIT) |
| HTML-Ansicht (P74) | `html/template` mit kontextabhängigem Escaping (Standardbibliothek) | Template-Crate nötig (`askama`, `minijinja`) |
| IBAN-Prüfung (P73) | Code aus `plugin-iban` (Go) übernehmbar | neu schreiben oder Crate |
| Abhängigkeiten / Lizenzen / SBOM | fast nur Standardbibliothek + 1 Modul | mehrere Crates (`cargo-deny` vorhanden) |
| Fuzzing | eingebaut (`go test -fuzz`), wie Runnel | `cargo-fuzz`/proptest, extra Toolchain |
| Nähe zu Runnel und Maintainer | Kern, `sdk-go`, `plugin-iban`, `plugin-ldap`, Lint- und CI-Regeln in Go | `plugin-faker`, `sdk-rust` (jünger, v0.1.0) |
| Leistung | mehr als genug (Rechnungen sind klein: KB bis wenige MB) | schneller, hier ohne Nutzen |
| Spätere Gemeinsamkeit mit `plugin-pdf` (Rust, Typst) | keine; Kopplung läuft über Workflows (`pdf.attachments`, `pdf.render`) | gemeinsamer Code möglich, aber laut Roadmap nicht nötig |

**Entscheidung: Go mit `sdk-go`.** Der Fall ist XML lesen, exakt rechnen, Regeln prüfen und HTML schreiben – alles mit
der Go-Standardbibliothek plus `shopspring/decimal` sicher und einfach lösbar. Dazu kommen der wiederverwendbare
IBAN-Code, dieselbe Decimal-Semantik wie im Kern, die vorhandene Go-Infrastruktur (CI, Lint, Release, Fuzzing) und
die Nähe zum Kern für Wartung durch Maintainer und Agenten. Rusts Stärken (Typst, Leistung) spielen hier keine Rolle;
die PDF-Teile bleiben bewusst in `plugin-pdf`.

## 5. Architektur

```text
plugin-einvoice/
├─ einvoice.plugin.yaml          # namespace: einvoice, requires: ">=1.0"
├─ main.go                       # newPlugin(): Registrierung, version
├─ detect.go read.go lines.go check.go view.go   # je Baustein eine Datei (Config, Reference, Run)
├─ internal/
│  ├─ xmlsafe/                   # Grenzen: Größe, Tiefe, Elemente, Textlänge; DOCTYPE ablehnen
│  ├─ invoice/                   # semantisches Modell EN 16931 (Invoice, Party, Line, TaxBreakdown, Totals …)
│  ├─ terms/                     # Tabelle BT → Feldname → Pfad CII → Pfad UBL (eine Quelle für Leser, Doku, Meldungen)
│  ├─ detect/                    # Syntax, Profil, Version aus Wurzel und Kennung
│  ├─ cii/  ubl/                 # Leser in das Modell; je ein Fuzz-Ziel
│  ├─ codelist/                  # ISO 4217, UNTDID 1001/4461/5305/5189/7161, UN/ECE Rec 20 (generiert, eingebettet)
│  ├─ rules/                     # Prüfregeln mit IDs (BR-*, BR-CO-*, BR-DE-*), Schweregrad, BT, Pfad
│  ├─ iban/                      # aus plugin-iban (siehe 10.2)
│  └─ view/                      # html/template + Design-Tokens (ab P74)
├─ testdata/                     # Beispiele mit Herkunft und Lizenz (README), Golden-JSON je Beispiel
├─ examples/eingangsrechnungen/  # Beispielprojekt, im runnel-test mitgeprüft
└─ Makefile, .golangci.yml, .github/workflows/, scripts/   # aus plugin-iban
```

**Ablauf je Aufruf:** Eingabe (Datei oder Text) → `xmlsafe` (Grenzen) → `detect` → `cii`/`ubl` → `invoice.Invoice`
→ Output (`read`), Datensätze (`lines`, `taxes`), Meldungen (`check`) oder HTML (`view`). Jeder Baustein liest selbst
(zustandslos, keine Zwischenspeicher über Aufrufe hinweg); Rechnungen sind klein genug.

### Bausteine und Konfiguration (Vorschlag)

Gemeinsame Eingabe aller Actions: genau eines von `path` (Datei, relativ zum Projektordner; UNC erlaubt) oder `xml`
(Text, z. B. aus `http.request`); optional `maxSize` (Standard 10 MiB). Nur XML; eine PDF wird mit Hinweis auf `pdf.attachments` abgelehnt (siehe 10.4).

| Typ | Art | Konfiguration (zusätzlich) | Output / Datensätze |
|---|---|---|---|
| `einvoice.detect` | Action | – | `syntax` (`CII`/`UBL`), `document` (`Invoice`/`CreditNote`), `profile` (`XRECHNUNG`, `EN16931`, `BASIC`, `BASICWL`, `MINIMUM`, `EXTENDED`, `PEPPOL`), `version`, `customizationId`, `isEInvoice` (bool, false bei MINIMUM/BASIC WL), `supported` |
| `einvoice.read` | Action | `failOnUnsupported`, `amounts` (`text`/`number`) | Kopf nach EN 16931: `number`, `date`, `typeCode`, `currency`, `dueDate`, `buyerReference`, `orderReference`, `seller{…}`, `buyer{…}`, `payment{iban, bic, reference, terms, discount}`, `totals{lineTotal, net, tax, gross, prepaid, due}`, `taxes[]`, `lineCount`, `notes[]`, dazu `format` wie bei `detect` |
| `einvoice.lines` | Transform | `field` (Feld mit Pfad im Datensatz) oder `path` als Eingabe; `keep` (Felder des Eingangs übernehmen), `prefix` | je Position: `invoiceNumber`, `lineId`, `itemName`, `sellerItemId`, `quantity` (decimal), `unit`, `netPrice` (decimal), `lineAmount` (decimal), `taxCategory`, `taxRate` (decimal), `orderLineRef`; mit `init` (Felder bekannt) |
| `einvoice.taxes` | Transform | wie `lines` | je Steuerkategorie/-satz: `category`, `rate`, `base`, `amount`, `exemptionReason` |
| `einvoice.check` | Action | `profile` (Standard: erkannt), `failOnInvalid`, `rules` (`all`/`errors`) | `valid`, `errors`, `warnings`, `messages[{rule, severity, term, path, text}]`, `simplified: true` |
| `einvoice.view` | Action | `output` (Pfad der HTML-Datei) oder Rückgabe als Text, `language` (`de`/`en`) | `path` bzw. `html` |
| `einvoice.write` | Action | Kopf und Positionen, `syntax`, `profile` | später (P75) |

- **Beträge im Action-Output** wählbar mit `amounts: text|number`, Standard `text` (`"1190.00"`, exakt, Punkt als
  Trennzeichen; in Ausdrücken mit `decimal()` weiterrechnen). In Transforms immer Feldtyp `decimal` (siehe 10.3).
- `einvoice.lines`/`taxes` als Transform mit Eingang (Datensätze aus `file.list` mit Pfad oder mit der XML als Text);
  **entschieden bei E3:** keine Kategorie (verhält sich wie `transform`), keine zweite Variante als Eingabe mit festem
  `path` – eine einzelne Datei liest `file.list` mit `pattern`. Das hält die Zahl der Typen klein.
- Fehlerbilder klar: Datei fehlt / zu groß / kein XML / DOCTYPE / unbekanntes Format / ZUGFeRD 1.0 / PDF statt XML
  (Hinweis auf `pdf.attachments`).

## 6. Sicherheit

Rechnungen kommen von außen und sind nicht vertrauenswürdig.

- **Kein XXE, kein Nachladen:** `encoding/xml` löst externe Entitäten nicht auf; zusätzlich wird jede `<!DOCTYPE>`
  abgelehnt (E-Rechnungen brauchen keine). Schemas werden nie geladen, schon gar nicht aus dem Netz. Das Plugin öffnet
  keine Netzverbindung.
- **Grenzen** (in `limits` der Referenz dokumentiert, konfigurierbar nach oben gedeckelt): Dateigröße (10 MiB),
  Verschachtelungstiefe (64), Elemente (1 Mio.), Textlänge je Element (1 MiB), Positionen (100.000), Meldungen von
  `check` (1.000), Größe des Outputs unter 16 MiB (Protokoll).
- **Abbruch:** `ctx` aus `$/cancelRequest` wird in den Lese-Schleifen geprüft.
- **Fuzz-Ziele** im selben PR wie die Parser: `FuzzDetect`, `FuzzReadCII`, `FuzzReadUBL` (Korpus aus testdata),
  wöchentlich in der CI.
- **HTML-Ansicht:** nur `html/template` (Escaping), keine Skripte, keine externen Ressourcen (CSS eingebettet), Links
  aus der Rechnung nicht als aktive Links.
- Eintrag „Sicherheit“ im README des Plugins; das Bedrohungsmodell von Runnel ändert sich nicht (keine neue Grenze im
  Kern; Plugin liest nur lokale Dateien mit den Rechten von Runnel).

## 7. Schritte

Je Schritt ein Issue und ein PR in `runnelhq/plugin-einvoice`, Titel `E<n>: …`, ≤ ca. 800 Zeilen Produktivcode.

| Schritt | Inhalt | Prüfen |
|---|---|---|
| **E0** Grundgerüst | `go.mod` (`sdk-go` v0.4.0, Go wie `plugin-iban`), `einvoice.plugin.yaml`, `main.go` ohne Bausteine bzw. mit `einvoice.detect`-Gerüst, Makefile, `.golangci.yml`, CI, Release-Workflow, `scripts/`, README-Gerüst, CHANGELOG, Versionstest | `make lint test dist` grün; `runnel plugins` zeigt das Plugin |
| **E1** P70 `einvoice.detect` | `xmlsafe`, `detect`, Profil-Tabelle, Testdaten mit Herkunft/Lizenz, `FuzzDetect` | Golden-Tests über alle Beispiele; Ablehnung von DOCTYPE, Übergröße, Tiefe |
| **E2a** P71 Modell + CII | `invoice`, `terms`, `cii`, `einvoice.read` für CII, Referenz (`outputs` aus `terms`), `FuzzReadCII` | Golden-JSON je CII-Beispiel; `runneltest.CheckReference` |
| **E2b** P71 UBL | `ubl` (Invoice, CreditNote), `FuzzReadUBL` | **Gleichheitstest:** dieselbe Rechnung als CII und UBL (Paare der KoSIT-Testsuite) ergibt denselben Output |
| **E3** P72 `lines`, `taxes` | Transforms mit `init`, Kategorien, Benchmark | Pipeline `file.list` → `einvoice.lines` → `csv.output` im runnel-test; Bench Datensätze/s |
| **E4a** P73 Prüfung Kern | `rules`: Pflichtfelder EN 16931, Rechnen (`BR-CO-10` … `BR-CO-16`, Steuern je Kategorie), Datums- und Dezimalformate, `einvoice.check` | Alle gültigen Beispiele `valid: true` (keine Fehlalarme); gezielt kaputte Varianten melden die erwartete Regel |
| **E4b** P73 Profile + XRechnung | `codelist` (generiert), Regeln je Profil, `BR-DE-*`, IBAN (siehe 10.2), MINIMUM/BASIC WL als „keine E-Rechnung“ | wie E4a; Abgleich der Regel-IDs mit dem KoSIT-Validator an Stichproben (manuell, Ergebnis im PR) |
| **E5** Beispiel + Release 0.1.0 | `examples/eingangsrechnungen` (Ordner → `einvoice.read` → `einvoice.check` → `db.upsert`, Fehler → `mail.send`; ZUGFeRD-Zweig mit `pdf.attachments`, sobald P13 da ist), README vollständig, Tag `v0.1.0` | runnel-test führt das Beispiel aus (ohne Mail) |
| **M6** Mockup P74 | HTML-Ansicht unter `design/mockups/` mit Tokens von Runnel, hell/dunkel, PNGs | Freigabe durch Maintainer (eigener PR) |
| **E6** P74 `einvoice.view` | Umsetzung nach Mockup; PDF über `pdf.render` (P62) im Beispiel | Golden-HTML; kein Skript, keine externe Ressource |
| **E7** P75 `einvoice.write` | später, mit Sendepflicht 2027/2028 bzw. auf Nachfrage; XRechnung CII/UBL, Prüfung des Ergebnisses mit `check`; ZUGFeRD zusammen mit P13 | Rundreise write → read; KoSIT-Validator in der CI (Java, nur dort) |

Reihenfolge: E0 → E1 → E2a → E2b → E3 / E4a (parallel möglich) → E4b → E5 (Release 0.1.0) → M6 → E6 → E7.

## 8. Tests und Qualität

- **Golden-Dateien:** je Beispiel `testdata/golden/<name>.read.json`, `.lines.json`, `.check.json`; neu erzeugen nur
  mit `-update` und Diff-Prüfung, im PR begründet.
- **Gleichheit CII ↔ UBL** als eigener Test (Kern des Nutzens).
- **Keine Fehlalarme:** jede gültige Datei der KoSIT-Testsuite muss `valid: true` ergeben; Regeln, die hier
  anschlagen, sind Fehler im Plugin.
- **Negativfälle:** aus gültigen Dateien abgeleitete, gezielt kaputte Varianten (Summe falsch, Pflichtfeld fehlt,
  falsche Währung, falsche IBAN) mit erwarteter Regel-ID.
- **Protokoll:** `runneltest` (Aufrufe, Transforms, `init`), `CheckReference`; Tests gegen Runnel `main` in der CI.
- **Plattformen:** Linux und Windows (Pfade, CRLF, BOM in XML, UTF-16-XML ablehnen oder lesen – in E1 entscheiden).
- Fuzzing wöchentlich, govulncheck, Lizenzprüfung bei `make dist`.

## 9. Abhängigkeiten

| Modul | Zweck | Lizenz |
|---|---|---|
| `github.com/runnelhq/sdk-go` v0.4.0 | Protokoll | MIT |
| `github.com/shopspring/decimal` (Version wie Runnel, v1.6.0) | exakte Beträge | MIT |
| IBAN-Code aus `plugin-iban` (Kopie, siehe 10.2) | BT-84 prüfen | MIT |

Alles andere aus der Standardbibliothek (`encoding/xml`, `html/template`, `embed`).

## 10. Entscheidungen des Maintainers (2026-12-10)

1. **Start jetzt.** Runnel 1.0 ist in Vorbereitung; das Plugin dient (wie weitere Plugins) auch zum Testen davon.
   `requires: ">=1.0"`; Release 0.1.0 des Plugins, sobald E5 fertig ist.
2. **IBAN-Code kopieren** aus `plugin-iban/internal/iban` nach `internal/iban` mit Herkunftsvermerk (Commit und
   Version im Kopfkommentar). Später zusammenführen (z. B. öffentliches Paket in `plugin-iban`).
3. **Beträge wählbar:** Option `amounts: text|number` an `einvoice.read` (und allen Actions mit Beträgen im Output),
   **Standard `text`** (exakt, Punkt als Trennzeichen). `number` gibt JSON-Zahlen aus; die Referenz weist auf mögliche
   Rundung hin. Transforms nutzen immer den Feldtyp `decimal`.
4. **Nur XML.** Das Plugin arbeitet ausschließlich mit der XML; woher sie kommt, ist egal (Datei, Text aus einem
   vorherigen Schritt). Bei ZUGFeRD holt ein Schritt davor die XML aus der PDF (`pdf.attachments`). Eine PDF als
   Eingabe wird mit klarer Meldung und diesem Hinweis abgelehnt; kein `pdfcpu`.
5. **Ja** zu den übrigen Vorschlägen: EXTENDED wie EN 16931 lesen, `detect` meldet das Profil, `check` warnt einmal;
   KoSIT-Testsuite (Apache-2.0) mit NOTICE ins Repository; Schritte E0–E7 als Issues in `runnelhq/plugin-einvoice`.
   Der Eintrag „Go“ für P18 in der Plugin-Roadmap von Runnel bleibt dem Maintainer (kein Zugriff aus dieser Sitzung).
6. **Codelisten** (Nachtrag bei E4b): Die Werte werden mit `internal/codelist/gen` aus der Schematron der
   EN 16931 (ConnectingEurope, EUPL-1.2) erzeugt; ins Repository kommen nur die Codewerte (`lists.go`), nicht die
   Schematron. **Release 0.1.0:** Den Tag setzt der Agent erst nach Rückfrage beim Maintainer.
