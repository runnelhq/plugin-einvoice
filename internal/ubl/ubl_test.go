package ubl

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

func read(t testing.TB, name string) *xmltree.Node {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	data, err = xmlsafe.Prepare(data, xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	root, err := xmltree.Parse(data, xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// Sub-lines of the extension of XRechnung follow their line and name it as parent.
func TestSubLines(t *testing.T) {
	inv := Read(read(t, "kosit/business-cases/extension/04.01a-INVOICE_ubl.xml"))
	subs := 0
	for i, l := range inv.Lines {
		if l.ParentID == "" {
			continue
		}
		subs++
		found := false
		for _, before := range inv.Lines[:i] {
			found = found || before.ID == l.ParentID
		}
		if !found {
			t.Errorf("line %s: parent %s not before it", l.ID, l.ParentID)
		}
	}
	if subs == 0 {
		t.Errorf("no sub-lines in %d lines", len(inv.Lines))
	}
}

func TestNote(t *testing.T) {
	tests := map[string][2]string{
		"#AAI#Text":     {"AAI", "Text"},
		"#ADU#":         {"ADU", ""},
		"Plain #AAI#":   {"", "Plain #AAI#"},
		"#aai#lower":    {"", "#aai#lower"},
		"#TOOLONG#text": {"", "#TOOLONG#text"},
	}
	for in, want := range tests {
		if n := note(in); n.Subject != want[0] || n.Text != want[1] {
			t.Errorf("note(%q) = %+v", in, n)
		}
	}
}

func FuzzRead(f *testing.F) {
	for _, name := range []string{
		"kosit/business-cases/standard/01.01a-INVOICE_ubl.xml",
		"kosit/business-cases/extension/04.01a-INVOICE_ubl.xml",
		"samples/ubl-creditnote.xml",
	} {
		data, err := os.ReadFile(filepath.Join("../../testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	lim := xmlsafe.Limits{MaxSize: 1 << 20, MaxDepth: 32, MaxElements: 10000, MaxText: 1 << 16}
	f.Fuzz(func(_ *testing.T, data []byte) {
		data, err := xmlsafe.Prepare(data, lim)
		if err != nil {
			return
		}
		root, err := xmltree.Parse(data, lim)
		if err != nil {
			return
		}
		_ = Read(root)
	})
}
