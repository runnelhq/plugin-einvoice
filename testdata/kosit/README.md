# Testdaten der KoSIT

Unveränderte Kopie der Testrechnungen aus der
[XRechnung Testsuite](https://github.com/itplr-kosit/xrechnung-testsuite) der Koordinierungsstelle für
IT-Standards (KoSIT), Ordner `src/test/business-cases` und `src/test/technical-cases`.

| | |
|---|---|
| Stand | Release 2026-08-31 (kompatibel mit XRechnung 3.0), Commit `1ce1dafffd035e5ce59a7ab0d3bf44ac14af16c9` |
| Lizenz | Apache License 2.0, siehe [LICENSE](LICENSE) |
| Inhalt | je Fall die Rechnung als CII (`*_uncefact.xml`) und als UBL (`*_ubl.xml`); alle gültig nach XRechnung 3.0 |

Die Dateien werden nur in den Tests verwendet und sind nicht Teil der Release-Archive. Aktualisieren: Ordner durch
die eines neuen Releases ersetzen, Stand oben anpassen, Golden-Dateien mit `go test ./... -update` neu erzeugen und
den Diff prüfen.
