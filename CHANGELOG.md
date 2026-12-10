# Änderungen

## v0.1.0 (unveröffentlicht)

### Neu

- Beispielprojekt `examples/eingangsrechnungen` (E5): alle Rechnungen eines Ordners lesen, prüfen und mit Positionen
  in SQLite ablegen, bei fehlerhaften Rechnungen eine Mail; läuft im Test gegen Runnel.
- `einvoice.check` prüft Codelisten (E4b): `BR-CL-01` bis `BR-CL-26`, soweit das Modell die Werte kennt; die Werte
  stammen aus den Prüfartefakten der EN 16931 (Release `validation-1.3.17`) und lassen sich mit
  `go run ./internal/codelist/gen` neu erzeugen.
- `einvoice.check` je Profil (E4b): Regeln der XRechnung (`BR-DE-*`, Unterpositionen der Extension `BR-DEX-02`/`03`),
  IBAN-Prüfung (Code aus plugin-iban übernommen), MINIMUM/BASIC WL als „keine E-Rechnung“, Warnung bei EXTENDED.
- `einvoice.check` (E4a): vereinfachte Prüfung nach EN 16931 mit den IDs der amtlichen Regeln – Pflichtangaben,
  Summen und Steuern, Regeln je Steuerkategorie, Nachkommastellen, Formate von Zahlen und Daten; Ergebnis mit `valid`,
  Anzahl der Fehler und Warnungen und den Meldungen (Regel, Schwere, BT, Pfad, Text); `failOnInvalid`.
- `einvoice.lines` und `einvoice.taxes` (E3): Transforms, die je Datensatz eine Rechnung lesen (Pfad oder XML im
  Feld) und je Position bzw. je Eintrag der Umsatzsteuer einen Datensatz weitergeben; Beträge als `decimal`, Daten als
  `date`, Felder schon beim Entwurf bekannt; nicht lesbare Rechnungen auf den Fehler-Link.
- `einvoice.read` (E2a): liest den Kopf einer E-Rechnung in CII nach den Begriffen der EN 16931 (Nummer, Daten,
  Referenzen, Verkäufer, Käufer, Zahlungsempfänger, Steuervertreter, Lieferung, Zahlung mit Konten, Karte, Lastschrift
  und Skonto, Nachlässe und Zuschläge, Steuern, Summen) mit Anzahl der Positionen und Format; Beträge als Text
  (Standard) oder Zahl (`amounts: number`).
- `einvoice.read` liest auch UBL (E2b): Rechnungen und Gutschriften der XRechnung und von Peppol BIS Billing, mit
  Unterpositionen der Extension der XRechnung; dieselben Felder wie bei CII.
- `einvoice.detect` (E1): erkennt Syntax (CII, UBL), Dokument (Rechnung, Gutschrift), Standard (XRechnung,
  ZUGFeRD/Factur-X, Peppol BIS Billing), Profil und Version einer E-Rechnung; meldet Profile, die keine E-Rechnung
  sind (MINIMUM, BASIC WL), veraltete und unbekannte Versionen und nicht unterstützte Dokumente (z. B. ZUGFeRD 1.0).
  Eingabe als Datei (`path`) oder Text (`xml`); sicheres Lesen ohne `<!DOCTYPE>` mit Grenzen für Größe, Tiefe und
  Elemente; PDFs werden mit Hinweis auf `pdf.attachments` abgelehnt.
- Grundgerüst des Plugins (E0): `einvoice.plugin.yaml` (Namensraum `einvoice`, `requires: ">=1.0"`), Programm mit
  SDK `v0.4.0` noch ohne Bausteine, Tests gegen Runnel, CI (Linux und Windows), Release-Archive mit Lizenzhinweisen,
  SBOM und Herkunftsnachweis.
