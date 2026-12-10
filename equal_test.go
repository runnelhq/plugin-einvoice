package main

import (
	"encoding/json"
	"math/big"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/runnelhq/sdk-go/runneltest"
)

// TestSameForCIIAndUBL reads every pair of the KoSIT test suite, the same invoice as CII
// and as UBL, and expects the same result apart from the format.
func TestSameForCIIAndUBL(t *testing.T) {
	c := runneltest.Start(t, newPlugin())
	read := func(name string) map[string]any {
		var out map[string]any
		raw, err := c.Execute("einvoice.read", map[string]any{"path": filepath.Join("testdata", filepath.FromSlash(name))})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		delete(out, "format")
		return out
	}
	pairs := 0
	for _, name := range examples(t) {
		ubl, ok := strings.CutSuffix(name, "_uncefact.xml")
		if !ok || !strings.HasPrefix(name, "kosit/") {
			continue
		}
		ubl += "_ubl.xml"
		if !exists(filepath.Join("testdata", filepath.FromSlash(ubl))) {
			continue
		}
		pairs++
		cii, u := read(name), read(ubl)
		base := strings.TrimSuffix(filepath.Base(name), "_uncefact.xml")
		for _, d := range diff("", cii, u) {
			if path, _, _ := strings.Cut(d, ":"); !slices.Contains(knownDifferences[base], path) {
				t.Errorf("%s: %s", strings.TrimPrefix(name, "kosit/"), d)
			}
		}
	}
	if pairs < 40 {
		t.Errorf("only %d pairs", pairs)
	}
}

// diff lists the paths where a (CII) and b (UBL) differ.
func diff(path string, a, b any) []string {
	switch av := a.(type) {
	case map[string]any:
		bv, _ := b.(map[string]any)
		var out []string
		for k := range av {
			out = append(out, diff(path+"."+k, av[k], bv[k])...)
		}
		return out
	case []any:
		bv, _ := b.([]any)
		if len(av) != len(bv) {
			return []string{path + ": CII " + js(a) + ", UBL " + js(b)}
		}
		var out []string
		for i := range av {
			out = append(out, diff(path+"[]", av[i], bv[i])...)
		}
		return out
	}
	if !reflect.DeepEqual(a, b) && !sameNumber(a, b) {
		return []string{path + ": CII " + js(a) + ", UBL " + js(b)}
	}
	return nil
}

func js(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// sameNumber reports whether a and b are texts of the same decimal number (19.00 and 19).
func sameNumber(a, b any) bool {
	as, ok1 := a.(string)
	bs, ok2 := b.(string)
	if !ok1 || !ok2 {
		return false
	}
	x, ok1 := new(big.Rat).SetString(as)
	y, ok2 := new(big.Rat).SetString(bs)
	return ok1 && ok2 && x.Cmp(y) == 0
}

// knownDifferences are differences in the content of the KoSIT test suite between the CII
// and the UBL file of a case (checked in the XML): other values, values in one file only,
// swapped fields. Every other difference is an error of a reader.
var knownDifferences = map[string][]string{
	"01.01_comprehensive_test": {"lines[].baseQuantity", "lines[].baseUnit", ".buyer.name", ".buyer.tradingName", ".payee.legalId.scheme", ".payee.legalId.value", ".precedingInvoices", ".seller.ids", ".totals.rounding"},
	"01.02_comprehensive_test": {"lines[].baseQuantity", "lines[].baseUnit", ".buyer.name", ".buyer.tradingName", ".payee.legalId.scheme", ".payee.legalId.value", ".totals.rounding"},
	"01.02a-INVOICE":           {".orderReference"},
	"01.03_comprehensive_test": {"lines[].baseQuantity", "lines[].baseUnit", ".buyer.name", ".buyer.tradingName", ".payee.legalId.scheme", ".payee.legalId.value", ".seller.contact.name", ".totals.rounding"},
	"01.04_comprehensive_test": {"lines[].baseQuantity", "lines[].baseUnit", ".buyer.name", ".buyer.tradingName", ".payee.legalId.scheme", ".payee.legalId.value", ".seller.contact.name", ".totals.rounding"},
	"01.05_minimal_test":       {".totals.tax"},
	"01.08a-INVOICE":           {".orderReference"},
	"01.09a-INVOICE":           {".orderReference"},
	"01.10a-INVOICE":           {".orderReference"},
	"01.11a-INVOICE":           {".orderReference"},
	"01.12a-INVOICE":           {".orderReference"},
	"01.13a-INVOICE":           {".orderReference"},
	"01.20a-INVOICE":           {".seller.address.city", ".seller.address.line1", ".totals.allowanceTotal", ".totals.chargeTotal", ".totals.prepaid"},
	"01.21a-INVOICE":           {".payment.meansText", ".seller.vatId", ".taxes[].exemptionReason", ".totals.allowanceTotal"},
	"02.01a-INVOICE":           {".totals.rounding"},
	"02.01a-cvd_INVOICE":       {"lines[].attributes[].name", "lines[].attributes[].value", "lines[].description", ".payee.legalId.scheme", ".payee.legalId.value", ".seller.ids", ".totals.rounding"},
	"02.02a-INVOICE":           {".totals.rounding"},
	"02.03a-INVOICE":           {".totals.rounding"},
	"02.04a-INVOICE":           {".totals.rounding"},
	"03.01a-INVOICE":           {".buyer.tradingName"},
	"03.06a-INVOICE":           {".buyer.address.city", ".buyer.address.postalCode", ".seller.address.city", ".seller.address.postalCode"},
	"03.07a-INVOICE":           {".payee.legalId.scheme", ".payee.legalId.value", ".seller.ids", ".totals.rounding"},
}

// TestSameLinesForCIIAndUBL compares the lines of every pair of the KoSIT test suite.
func TestSameLinesForCIIAndUBL(t *testing.T) {
	lines := func(name string) any {
		doc, err := parse(nil, detectConfig{source: source{Path: filepath.Join("testdata", filepath.FromSlash(name))}})
		if err != nil || doc.invoice == nil {
			t.Fatalf("%s: %v", name, err)
		}
		raw, err := json.Marshal(doc.invoice.Lines)
		if err != nil {
			t.Fatal(err)
		}
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, name := range examples(t) {
		ubl, ok := strings.CutSuffix(name, "_uncefact.xml")
		if !ok || !strings.HasPrefix(name, "kosit/") || !exists(filepath.Join("testdata", filepath.FromSlash(ubl+"_ubl.xml"))) {
			continue
		}
		base := strings.TrimSuffix(filepath.Base(name), "_uncefact.xml")
		for _, d := range diff("lines", lines(name), lines(ubl+"_ubl.xml")) {
			if path, _, _ := strings.Cut(d, ":"); !slices.Contains(knownDifferences[base], path) {
				t.Errorf("%s: %s", strings.TrimPrefix(name, "kosit/"), d)
			}
		}
	}
}
