package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	runnel "github.com/runnelhq/sdk-go"
	"github.com/runnelhq/sdk-go/runneltest"
)

const (
	ciiStandard = "testdata/kosit/business-cases/standard/01.01a-INVOICE_uncefact.xml"
	ublStandard = "testdata/kosit/business-cases/standard/01.01a-INVOICE_ubl.xml"
	ublSubLines = "testdata/kosit/business-cases/extension/04.01a-INVOICE_ubl.xml"
)

func files(paths ...string) runnel.Batch {
	b := runnel.Batch{Fields: runnel.Fields{{Name: "path", Type: runnel.TypeString}, {Name: "size", Type: runnel.TypeInt}}}
	for _, p := range paths {
		b.Rows = append(b.Rows, []any{p, 1})
	}
	return b
}

func TestLines(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	res, err := c.RunTransform("einvoice.lines", map[string]any{"field": "path"}, files(ciiStandard, ublStandard))
	if err != nil || res.Error != "" {
		t.Fatalf("run = %+v, %v", res, err)
	}
	recs := res.Records(runnel.ToMain)
	if len(recs) < 2 || len(recs)%2 != 0 {
		t.Fatalf("%d records", len(recs))
	}
	half := len(recs) / 2
	for i, r := range recs[:half] {
		u := recs[half+i]
		if r["path"] != ciiStandard || u["path"] != ublStandard || r["size"] == nil {
			t.Errorf("record %d lacks the input: %v", i, r)
		}
		for _, f := range []string{"invoiceNumber", "invoiceDate", "currency", "lineId", "itemName", "quantity", "unit", "netPrice", "lineAmount", "taxCategory", "taxRate"} {
			if r[f] == nil || r[f] != u[f] {
				t.Errorf("line %d: %s = %v (CII) and %v (UBL)", i+1, f, r[f], u[f])
			}
		}
	}
	if len(res.Records(runnel.ToError)) != 0 {
		t.Errorf("errors: %v", res.Records(runnel.ToError))
	}
}

func TestLinesSubLines(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	res, err := c.RunTransform("einvoice.lines", map[string]any{"field": "path", "keepInput": false, "prefix": "inv_"}, files(ublSubLines))
	if err != nil || res.Error != "" {
		t.Fatalf("run = %+v, %v", res, err)
	}
	subs := 0
	for _, r := range res.Records(runnel.ToMain) {
		if _, ok := r["path"]; ok {
			t.Fatalf("input kept: %v", r)
		}
		if r["inv_parentLineId"] != nil {
			subs++
		}
	}
	if subs == 0 {
		t.Error("no sub-lines")
	}
}

func TestTaxes(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	res, err := c.RunTransform("einvoice.taxes", map[string]any{"field": "path"}, files(ciiStandard, ublStandard))
	if err != nil || res.Error != "" {
		t.Fatalf("run = %+v, %v", res, err)
	}
	recs := res.Records(runnel.ToMain)
	if len(recs) != 2 {
		t.Fatalf("records = %v", recs)
	}
	for _, r := range recs {
		if r["category"] != "S" || r["rate"] != "7" || r["base"] == nil || r["amount"] == nil {
			t.Errorf("record = %v", r)
		}
	}
}

func TestLinesXML(t *testing.T) {
	data, err := os.ReadFile(ublStandard)
	if err != nil {
		t.Fatal(err)
	}
	c := runneltest.Start(t, newPlugin())
	b := runnel.Batch{Fields: runnel.Fields{{Name: "body", Type: runnel.TypeString}}, Rows: [][]any{{string(data)}}}
	res, err := c.RunTransform("einvoice.lines", map[string]any{"field": "body", "content": "xml", "keepInput": false}, b)
	if err != nil || res.Error != "" || len(res.Records(runnel.ToMain)) == 0 {
		t.Fatalf("run = %+v, %v", res, err)
	}
}

func TestLinesErrors(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	b := files("testdata/missing.xml", "testdata/samples/zugferd-1.0.xml", ciiStandard)
	b.Rows = append(b.Rows, []any{nil, 0}, []any{"", 0})
	res, err := c.RunTransform("einvoice.lines", map[string]any{"field": "path"}, b)
	if err != nil || res.Error != "" {
		t.Fatalf("run = %+v, %v", res, err)
	}
	bad := res.Records(runnel.ToError)
	if len(bad) != 4 {
		t.Fatalf("errors = %v", bad)
	}
	for _, want := range []string{"missing.xml", "ZUGFeRD 1.0", "empty", "empty"} {
		found := false
		for _, r := range bad {
			found = found || strings.Contains(r["_error"].(string), want)
		}
		if !found {
			t.Errorf("no error with %q: %v", want, bad)
		}
	}
	for _, r := range bad {
		if r["_errorField"] != "path" {
			t.Errorf("error record = %v", r)
		}
	}
	if len(res.Records(runnel.ToMain)) == 0 {
		t.Error("good invoice lost")
	}

	res, err = c.RunTransform("einvoice.lines", map[string]any{"field": "file"}, files(ciiStandard))
	if err != nil || !strings.Contains(res.Error, `"file"`) {
		t.Errorf("run = %+v, %v", res, err)
	}
}

func TestLinesInit(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	in := runnel.InitInput{Input: runnel.RecordSchema{Fields: files().Fields}}
	res, err := c.Init("einvoice.lines", map[string]any{"field": "path"}, in)
	if err != nil || len(res.Problems) != 0 || res.Output == nil {
		t.Fatalf("init = %+v, %v", res, err)
	}
	if got := res.Output.Fields; len(got) != 2+len(lineExplosion.columns) || got[0].Name != "path" || got[2].Name != "invoiceNumber" {
		t.Errorf("fields = %v", got)
	}

	res, err = c.Init("einvoice.taxes", map[string]any{"field": "file", "keepInput": false}, in)
	if err != nil || len(res.Problems) != 1 || res.Problems[0].Path != "field" || len(res.Output.Fields) != len(taxExplosion.columns) {
		t.Errorf("init = %+v, %v", res, err)
	}

	clash := runnel.InitInput{Input: runnel.RecordSchema{Fields: runnel.Fields{{Name: "path"}, {Name: "currency"}}}}
	res, err = c.Init("einvoice.taxes", map[string]any{"field": "path"}, clash)
	if err != nil || len(res.Problems) != 1 || res.Problems[0].Path != "prefix" {
		t.Errorf("init = %+v, %v", res, err)
	}
	res, err = c.Init("einvoice.taxes", map[string]any{"field": "path", "prefix": "inv_"}, clash)
	if err != nil || len(res.Problems) != 0 {
		t.Errorf("init = %+v, %v", res, err)
	}
}

// BenchmarkLines measures the lines of one invoice with sub-lines per record.
func BenchmarkLines(b *testing.B) {
	c := explodeConfig{Field: "path"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := lineExplosion.rowsOf(".", c, ublSubLines); err != nil {
			b.Fatal(err)
		}
	}
}

// TestPipelineWithRunnel reads the lines of a folder of invoices in a pipeline of Runnel
// (needs RUNNEL_BIN): file.list, einvoice.lines, csv.output.
func TestPipelineWithRunnel(t *testing.T) {
	p := runneltest.NewProject(t, ".", "einvoice.plugin.yaml")
	for name, from := range map[string]string{"in/a.xml": ciiStandard, "in/b.xml": ublStandard, "in/c.xml": "testdata/samples/zugferd-1.0.xml"} {
		data, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		p.WriteFile(name, string(data))
	}
	p.WriteFile("pipelines/lines.pipeline.yaml", `kind: Pipeline
apiVersion: runnel/v1
transforms:
  - id: files
    type: file.list
    with:
      folder: in
      pattern: "*.xml"
  - id: lines
    type: einvoice.lines
    with:
      field: path
  - id: good
    type: csv.output
    with:
      path: lines.csv
      encoding: utf-8
      fields: [{ name: name }, { name: invoiceNumber }, { name: lineId }, { name: quantity }, { name: lineAmount }]
  - id: bad
    type: csv.output
    with:
      path: bad.csv
      encoding: utf-8
      fields: [{ name: name }, { name: _error }]
links:
  - { from: files, to: lines }
  - { from: lines, to: good }
  - { from: lines, to: bad, type: error }
`)
	if out, code := p.Validate(); code != 0 {
		t.Fatalf("validate: exit %d\n%s", code, out)
	}
	if out, code := p.Run("pipelines/lines.pipeline.yaml"); code != 0 {
		t.Fatalf("run: exit %d\n%s", code, out)
	}
	good, _ := os.ReadFile(filepath.Join(p.Dir, "lines.csv"))
	bad, _ := os.ReadFile(filepath.Join(p.Dir, "bad.csv"))
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(good), "\r", "")), "\n")
	if len(lines) != 5 || lines[0] != "name,invoiceNumber,lineId,quantity,lineAmount" || !strings.HasPrefix(lines[1], "a.xml,123456XX,") || !strings.HasPrefix(lines[4], "b.xml,123456XX,") {
		t.Errorf("lines.csv:\n%s", good)
	}
	if !strings.Contains(string(bad), "c.xml,") || !strings.Contains(string(bad), "ZUGFeRD 1.0") {
		t.Errorf("bad.csv:\n%s", bad)
	}
}
