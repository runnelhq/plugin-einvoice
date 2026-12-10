# Codelisten

`lists.go` enthält die Werte der Codelisten, gegen die `einvoice.check` prüft (`BR-CL-*`): Rechnungsarten, Währungen,
Länder, Zahlungsmittel, Steuerkategorien, Gründe für Nachlässe und Zuschläge, Schemata von Kennungen und
elektronischen Adressen, Befreiungsgründe (VATEX) und Einheiten.

**Herkunft:** Die Werte stammen aus den Prüfartefakten der EN 16931 von CEN/TC 434
([ConnectingEurope/eInvoicing-EN16931](https://github.com/ConnectingEurope/eInvoicing-EN16931), Datei
`ubl/schematron/codelist/EN16931-UBL-codes.sch`). Übernommen werden nur die Codewerte selbst – Codes aus Normen von
ISO, UN/CEFACT und der CEF (z. B. `EUR`, `DE`, `H87`). Die Schematron-Datei (EUPL-1.2) liegt nicht in diesem
Repository; die Release steht in `lists.go` (`Release`).

**Neu erzeugen** (bei einer neuen Release der Prüfartefakte):

```bash
git clone --depth 1 --branch validation-1.3.17 https://github.com/ConnectingEurope/eInvoicing-EN16931.git /tmp/en16931
go run ./internal/codelist/gen /tmp/en16931/ubl/schematron/codelist/EN16931-UBL-codes.sch validation-1.3.17
```

Danach `go test ./...` und den Diff von `lists.go` im PR begründen.
