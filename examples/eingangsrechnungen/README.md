# Beispiel: Eingangsrechnungen

Ein Runnel-Projekt, das alle E-Rechnungen eines Ordners liest, prüft und in einer SQLite-Datenbank ablegt; bei einer
fehlerhaften Rechnung geht eine Mail heraus (oder, ohne Empfänger, eine Warnung ins Protokoll).

```
eingang/*.xml ─▶ eingang (Workflow)
                  ├─ tabellen     db.execute       legt rechnungen und positionen an
                  ├─ liste        file.list        alle *.xml im Ordner EINGANG
                  ├─ rechnungen   core.run-workflow  je Datei: rechnung
                  │                 lesen      einvoice.read     Kopf, Summen, Zahlung
                  │                 pruefen    einvoice.check    EN 16931 und XRechnung
                  │                 speichern  db.execute        Zeile in rechnungen (neu oder aktualisiert)
                  │                 mail / warnung               nur bei fehlerhafter Rechnung
                  ├─ positionen   core.run-pipeline  positionen
                  │                 file.list ─▶ einvoice.lines ─▶ core.select-fields ─▶ db.upsert
                  └─ bericht      core.log         gelesen, fehlerhaft, nicht lesbar
```

## Ausführen

Das Plugin muss im Projekt liegen und freigegeben sein (siehe [Installieren](../../README.md#installieren)), z. B. unter
`plugins/einvoice/`. Dann:

```bash
runnel validate .
```

```bash
runnel run -v workflows/eingang.workflow.yaml
```

Das Ergebnis liegt in `out/belege.db`:

| Tabelle | Inhalt |
|---|---|
| `rechnungen` | je Datei: Nummer, Datum, Verkäufer, Währung, Netto, Brutto, Zahlbetrag, Fälligkeit, IBAN, Profil, `gueltig` (1/0), Anzahl der Fehler |
| `positionen` | je Position: Rechnungsnummer, Position, Artikel, Menge, Einheit, Nettobetrag, Steuersatz |

Mit den drei Rechnungen in [`eingang/`](eingang/README.md) gibt der Workflow `GELESEN = 3` und `FEHLERHAFT = 1` aus:
`03-fehlerhaft.xml` hat einen falschen Zahlbetrag (`BR-CO-16`). Ein zweiter Lauf aktualisiert die Zeilen, statt sie
doppelt anzulegen.

## Anpassen

| Variable (`project.yaml`) | Bedeutung | Standard |
|---|---|---|
| `EINGANG` | Ordner mit den Rechnungen | `eingang` |
| `MAIL_TO` | Empfänger der Meldung über fehlerhafte Rechnungen; leer: Warnung im Protokoll | leer |
| `SMTP_HOST`, `SMTP_PORT` | Mailserver (unverschlüsselt, ohne Anmeldung – nur für einen Relay im eigenen Netz) | `localhost`, `1025` |

Für einen echten Mailserver `connections/mail.connection.yaml` mit TLS und Anmeldung anpassen.

**ZUGFeRD/Factur-X als PDF:** Das Beispiel liest nur XML. Liegen PDFs im Eingang, holt ein Schritt davor die XML aus
der PDF/A-3 (`pdf.attachments` aus `plugin-pdf`); ein solcher Zweig kommt in das Beispiel, sobald `plugin-pdf` es
bietet.

Eine Datei, die keine lesbare E-Rechnung ist, lässt nur ihren eigenen Durchlauf scheitern (`continueOnEntryError`);
in der Pipeline geht sie über den Fehler-Link ins Protokoll.
