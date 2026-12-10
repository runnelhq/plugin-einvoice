package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

func TestInitialize(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	if c.Initialized.Name != "einvoice" || c.Initialized.Version != version {
		t.Fatalf("initialize = %+v", c.Initialized)
	}
	if _, err := c.Describe(); err != nil {
		t.Fatal(err)
	}
}

// No type has a category, so that Runnel shows them in the group "Plugin: einvoice".
func TestNoCategories(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	raw, err := c.Call("describe", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"category"`) {
		t.Errorf("describe names a category: %s", raw)
	}
}

// TestReference checks the reference of every type with the rules of Runnel.
func TestReference(t *testing.T) {
	runneltest.CheckReference(t, newPlugin())
}

func TestVersionMatchesPluginYAML(t *testing.T) {
	data, err := os.ReadFile("einvoice.plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^version:\s*(\S+)`).FindSubmatch(data)
	if m == nil || string(m[1]) != version {
		t.Errorf("einvoice.plugin.yaml has version %q, the program %q", m, version)
	}
}

// TestWithRunnel loads the plugin in a project of Runnel (needs RUNNEL_BIN): Runnel trusts
// and starts it and validates the project.
func TestWithRunnel(t *testing.T) {
	p := runneltest.NewProject(t, ".", "einvoice.plugin.yaml")
	out, code := p.Runnel("plugins", p.Dir)
	if code != 0 || !strings.Contains(out, "einvoice") || !strings.Contains(out, "trusted") || strings.Contains(out, "not trusted") {
		t.Fatalf("runnel plugins: exit %d\n%s", code, out)
	}
	// validate needs at least one workflow; the plugin is loaded with the project either way.
	p.WriteFile("workflows/empty.workflow.yaml", "kind: Workflow\napiVersion: runnel/v1\nactions:\n  - id: start\n    type: core.start\n")
	if out, code := p.Validate(); code != 0 {
		t.Fatalf("validate: exit %d\n%s", code, out)
	}

	// einvoice.detect with a path relative to the project folder.
	data, err := os.ReadFile("testdata/kosit/business-cases/standard/01.01a-INVOICE_uncefact.xml")
	if err != nil {
		t.Fatal(err)
	}
	p.WriteFile("invoices/in.xml", string(data))
	p.WriteFile("workflows/detect.workflow.yaml", `kind: Workflow
apiVersion: runnel/v1
parameters:
  - name: FILE
outputs:
  - name: PROFILE
    value: "{{ results.detect.output.profile }} {{ results.detect.output.version }} {{ results.detect.output.syntax }}"
actions:
  - id: start
    type: core.start
  - id: detect
    type: einvoice.detect
    with:
      path: ${FILE}
      failOnUnsupported: true
links:
  - { from: start, to: detect }
`)
	if out, code := p.Validate(); code != 0 {
		t.Fatalf("validate: exit %d\n%s", code, out)
	}
	out, code = p.Run("workflows/detect.workflow.yaml", "FILE=invoices/in.xml")
	if code != 0 || !strings.Contains(out, `output PROFILE = "XRECHNUNG 3.0 CII"`) {
		t.Fatalf("run: exit %d\n%s", code, out)
	}
	p.WriteFile("workflows/read.workflow.yaml", `kind: Workflow
apiVersion: runnel/v1
outputs:
  - name: SUMMARY
    value: "{{ results.read.output.number }} {{ results.read.output.seller.address.city }} {{ results.read.output.totals.due }} {{ results.read.output.lineCount }}"
actions:
  - id: start
    type: core.start
  - id: read
    type: einvoice.read
    with:
      path: invoices/in.xml
links:
  - { from: start, to: read }
`)
	out, code = p.Run("workflows/read.workflow.yaml")
	if code != 0 || !strings.Contains(out, `output SUMMARY = "123456XX [Seller city] 336.9 2"`) {
		t.Fatalf("run read: exit %d\n%s", code, out)
	}
	p.WriteFile("invoices/order.xml", `<Order xmlns="urn:oasis:names:specification:ubl:schema:xsd:Order-2"/>`)
	out, code = p.Run("workflows/detect.workflow.yaml", "FILE=invoices/order.xml")
	if code != 1 || !strings.Contains(out, "no supported e-invoice") {
		t.Fatalf("run with an order: exit %d\n%s", code, out)
	}
}
