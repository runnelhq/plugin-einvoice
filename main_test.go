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
}
