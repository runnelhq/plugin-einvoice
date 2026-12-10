package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

// TestDetectGolden runs einvoice.detect on every example; testdata/golden/detect.json holds
// the results.
func TestDetectGolden(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	results := map[string]any{}
	for _, name := range examples(t) {
		raw, err := c.Execute("einvoice.detect", map[string]any{"path": filepath.Join("testdata", filepath.FromSlash(name))})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		results[name] = raw
	}
	checkGolden(t, "detect", results)
}

func TestDetectInput(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	var out format
	xml := `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:CustomizationID>urn:cen.eu:en16931:2017</cbc:CustomizationID></Invoice>`
	if err := c.ExecuteInto("einvoice.detect", map[string]any{"xml": "\xef\xbb\xbf" + xml}, &out); err != nil {
		t.Fatal(err)
	}
	if !out.Supported || out.Syntax != "UBL" || out.Profile != "EN16931" || out.Warnings == nil {
		t.Errorf("output = %+v", out)
	}
	utf16 := filepath.Join(t.TempDir(), "utf16.xml")
	if err := os.WriteFile(utf16, []byte("\xff\xfe<\x00a\x00/\x00>\x00"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		config map[string]any
		err    string
	}{
		{map[string]any{}, "give path or xml"},
		{map[string]any{"path": "a.xml", "xml": "<a/>"}, "not both"},
		{map[string]any{"path": "testdata/missing.xml"}, "does not exist"},
		{map[string]any{"path": "testdata"}, "is a folder"},
		{map[string]any{"xml": "%PDF-1.7\n..."}, "take the XML out of the PDF first"},
		{map[string]any{"xml": "Rechnung"}, "not XML"},
		{map[string]any{"path": utf16}, "UTF-16"},
		{map[string]any{"path": "testdata/kosit/business-cases/standard/01.01a-INVOICE_ubl.xml", "maxSize": 1000}, "larger than 1000 bytes"},
		{map[string]any{"xml": "<a/>", "maxSize": 200 << 20}, "maxSize must be between"},
		{map[string]any{"path": "testdata/samples/zugferd-1.0.xml", "failOnUnsupported": true}, "no supported e-invoice: ZUGFeRD 1.0"},
	}
	for _, tt := range tests {
		if _, err := c.Execute("einvoice.detect", tt.config); err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%v: err = %v, want %q", tt.config, err, tt.err)
		}
	}
}
