package cii

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

func FuzzRead(f *testing.F) {
	for _, name := range []string{
		"kosit/business-cases/standard/01.01a-INVOICE_uncefact.xml",
		"kosit/business-cases/standard/03.01a-INVOICE_uncefact.xml",
		"samples/cii-creditnote.xml",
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
