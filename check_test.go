package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

// TestCheckGolden runs einvoice.check on every example; testdata/golden/check.json holds the
// results. Every example of the KoSIT is valid: the check raises no false alarm.
func TestCheckGolden(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	results := map[string]any{}
	for _, name := range examples(t) {
		var out checkOutput
		if err := c.ExecuteInto("einvoice.check", map[string]any{"path": filepath.Join("testdata", filepath.FromSlash(name))}, &out); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.HasPrefix(name, "kosit/") && (!out.Valid || len(out.Messages) != 0) {
			t.Errorf("%s: %+v", name, out.Messages)
		}
		if !out.Simplified {
			t.Errorf("%s: not simplified", name)
		}
		results[name] = out
	}
	checkGolden(t, "check", results)
}

func TestCheckInvalid(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	path := "testdata/samples/ubl-peppol.xml"
	var out checkOutput
	if err := c.ExecuteInto("einvoice.check", map[string]any{"path": path, "rules": "errors"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Valid || out.Errors == 0 || out.Errors != len(out.Messages) || out.Format.Profile != "PEPPOL" {
		t.Errorf("output = %+v", out)
	}
	_, err := c.Execute("einvoice.check", map[string]any{"path": path, "failOnInvalid": true})
	if err == nil || !strings.Contains(err.Error(), "is invalid: BR-06: Seller name is missing;") || !strings.Contains(err.Error(), "more)") {
		t.Errorf("err = %v", err)
	}
	if _, err := c.Execute("einvoice.check", map[string]any{"path": ciiStandard, "failOnInvalid": true}); err != nil {
		t.Errorf("valid invoice: %v", err)
	}

	if err := c.ExecuteInto("einvoice.check", map[string]any{"path": "testdata/samples/zugferd-1.0.xml"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Valid || len(out.Messages) != 1 || out.Messages[0].Rule != "EINV-FORMAT" {
		t.Errorf("output = %+v", out)
	}
	if _, err := c.Execute("einvoice.check", map[string]any{"path": "testdata/samples/zugferd-1.0.xml", "failOnUnsupported": true}); err == nil {
		t.Error("no error with failOnUnsupported")
	}
}

// TestCheckBroken changes a valid invoice of the KoSIT and expects the rule.
func TestCheckBroken(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	xml := readTestFile(t, ciiStandard)
	for old, rule := range map[string]string{
		"<ram:GrandTotalAmount>336.9</ram:GrandTotalAmount>": "BR-CO-15",
		"<ram:LineTotalAmount>314.86</ram:LineTotalAmount>":  "BR-CO-10",
		"<ram:CalculatedAmount>22.04</ram:CalculatedAmount>": "BR-CO-17",
	} {
		if !strings.Contains(xml, old) {
			t.Fatalf("%s not in the example", old)
		}
		broken := strings.Replace(xml, old, strings.Replace(old, ">", ">1", 1), 1)
		var out checkOutput
		if err := c.ExecuteInto("einvoice.check", map[string]any{"xml": broken}, &out); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, m := range out.Messages {
			found = found || m.Rule == rule
		}
		if out.Valid || !found {
			t.Errorf("%s: %+v", rule, out.Messages)
		}
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCheckLimit(t *testing.T) {
	doc, err := parse(".", detectConfig{source: source{Path: ciiStandard}})
	if err != nil {
		t.Fatal(err)
	}
	line := doc.invoice.Lines[0]
	line.Unit, line.ItemName = "", ""
	for range 600 {
		doc.invoice.Lines = append(doc.invoice.Lines, line)
	}
	out := check(doc, false)
	if len(out.Messages) != maxMessages || out.Errors <= maxMessages || out.Valid {
		t.Errorf("%d messages, %d errors", len(out.Messages), out.Errors)
	}
}

// TestCheckWithRunnel checks an invoice in a workflow of Runnel (needs RUNNEL_BIN).
func TestCheckWithRunnel(t *testing.T) {
	p := runneltest.NewProject(t, ".", "einvoice.plugin.yaml")
	p.WriteFile("in/good.xml", readTestFile(t, ublStandard))
	p.WriteFile("in/bad.xml", strings.Replace(readTestFile(t, ublStandard), "<cbc:PayableAmount currencyID=\"EUR\">", "<cbc:PayableAmount currencyID=\"EUR\">1", 1))
	p.WriteFile("workflows/check.workflow.yaml", `kind: Workflow
apiVersion: runnel/v1
parameters:
  - name: FILE
outputs:
  - name: RESULT
    value: "{{ results.check.output.valid }} {{ results.check.output.errors }} {{ results.check.output.simplified }}"
actions:
  - id: start
    type: core.start
  - id: check
    type: einvoice.check
    with:
      path: ${FILE}
links:
  - { from: start, to: check }
`)
	if out, code := p.Validate(); code != 0 {
		t.Fatalf("validate: exit %d\n%s", code, out)
	}
	if out, code := p.Run("workflows/check.workflow.yaml", "FILE=in/good.xml"); code != 0 || !strings.Contains(out, `output RESULT = "true 0 true"`) {
		t.Fatalf("run good: exit %d\n%s", code, out)
	}
	if out, code := p.Run("workflows/check.workflow.yaml", "FILE=in/bad.xml"); code != 0 || !strings.Contains(out, `output RESULT = "false 1 true"`) {
		t.Fatalf("run bad: exit %d\n%s", code, out)
	}
}
