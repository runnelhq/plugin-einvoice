package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

// TestReadGolden runs einvoice.read on every example in CII; testdata/golden/read-cii.json
// holds the results.
func TestReadGolden(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	results := map[string]any{}
	for _, name := range examples(t) {
		if !strings.HasSuffix(name, "_uncefact.xml") && !strings.HasPrefix(name, "samples/cii-") {
			continue
		}
		raw, err := c.Execute("einvoice.read", map[string]any{"path": filepath.Join("testdata", filepath.FromSlash(name))})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		results[name] = raw
	}
	checkGolden(t, "read-cii", results)
}

func TestReadAmounts(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	path := "testdata/kosit/business-cases/standard/01.10a-INVOICE_uncefact.xml"
	raw, err := c.Execute("einvoice.read", map[string]any{"path": path, "amounts": "number"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"due":`, `"percent":2.00`, `"base":null`, `"lineCount":`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("output lacks %s: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), `"due":"`) {
		t.Errorf("due is text: %s", raw)
	}
	var out struct {
		Number  string `json:"number"`
		Payment struct {
			Discounts []map[string]any `json:"discounts"`
		} `json:"payment"`
		Totals map[string]any `json:"totals"`
	}
	if err := c.ExecuteInto("einvoice.read", map[string]any{"path": path}, &out); err != nil {
		t.Fatal(err)
	}
	if _, ok := out.Totals["due"].(string); !ok || len(out.Payment.Discounts) != 3 {
		t.Errorf("output = %+v", out)
	}
}

func TestReadUnsupported(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	var out struct {
		Number string `json:"number"`
		Notes  []any  `json:"notes"`
		Format format `json:"format"`
	}
	if err := c.ExecuteInto("einvoice.read", map[string]any{"path": "testdata/samples/zugferd-1.0.xml"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Format.Supported || out.Number != "" || out.Notes == nil || !strings.Contains(out.Format.Error, "ZUGFeRD 1.0") {
		t.Errorf("output = %+v", out)
	}
	if _, err := c.Execute("einvoice.read", map[string]any{"path": "testdata/samples/zugferd-1.0.xml", "failOnUnsupported": true}); err == nil {
		t.Error("no error with failOnUnsupported")
	}
	if _, err := c.Execute("einvoice.read", map[string]any{"xml": "%PDF-1.7"}); err == nil || !strings.Contains(err.Error(), "pdf.attachments") {
		t.Errorf("err = %v", err)
	}
}
