package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

// TestExampleWithRunnel runs the example examples/eingangsrechnungen in Runnel (needs
// RUNNEL_BIN): three invoices, one of them with a wrong amount due, go into the database.
func TestExampleWithRunnel(t *testing.T) {
	p := runneltest.NewProject(t, ".", "einvoice.plugin.yaml")
	root := filepath.Join("examples", "eingangsrechnungen")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p.WriteFile(filepath.ToSlash(rel), string(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if out, code := p.Validate(); code != 0 {
		t.Fatalf("validate: exit %d\n%s", code, out)
	}
	for run := range 2 { // the second run updates the rows instead of adding them
		out, code := p.Run("workflows/eingang.workflow.yaml")
		if code != 0 || !strings.Contains(out, "output GELESEN = 3") || !strings.Contains(out, "output FEHLERHAFT = 1") {
			t.Fatalf("run %d: exit %d\n%s", run+1, code, out)
		}
		if !strings.Contains(out, "BR-CO-16") {
			t.Errorf("run %d: the warning on the wrong invoice is missing\n%s", run+1, out)
		}
	}

	p.WriteFile("workflows/abfrage.workflow.yaml", `kind: Workflow
apiVersion: runnel/v1
outputs:
  - name: RECHNUNGEN
    value: "{{ join(map(results.rechnungen.output.rows, .nummer + '/' + string(.gueltig) + '/' + string(.fehler) + '/' + .iban), ' ') }}"
  - name: POSITIONEN
    value: "{{ results.positionen.output.value }}"
actions:
  - id: start
    type: core.start
  - id: rechnungen
    type: db.query
    with:
      connection: belege
      sql: SELECT nummer, gueltig, fehler, iban FROM rechnungen ORDER BY datei
  - id: positionen
    type: db.query
    with:
      connection: belege
      sql: SELECT COUNT(*) FROM positionen
links:
  - { from: start, to: rechnungen }
  - { from: rechnungen, to: positionen }
`)
	out, code := p.Run("workflows/abfrage.workflow.yaml")
	want := `output RECHNUNGEN = "123456XX/1/0/DE79000000001234567890 RR123456/1/0/DE79000000001234567890 1234/78/901/0/1/DE79000000001234567890"`
	if code != 0 || !strings.Contains(out, want) || !strings.Contains(out, `output POSITIONEN = "5"`) {
		t.Fatalf("query: exit %d, want %s and 5 lines\n%s", code, want, out)
	}
}
