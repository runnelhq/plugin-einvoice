package detect

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
)

const testdata = "../../testdata"

// examples are all XML files of the test data, as paths relative to testdata with /.
func examples(t testing.TB) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(testdata, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".xml") && !strings.Contains(filepath.ToSlash(path), "/golden/") {
			rel, _ := filepath.Rel(testdata, path)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if len(files) < 100 {
		t.Fatalf("only %d examples in %s", len(files), testdata)
	}
	return files
}

func detectFile(t testing.TB, name string) Result {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	data, err = xmlsafe.Prepare(data, xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	r, err := Detect(data, xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r
}

// All files of KoSIT are XRechnung 3.0, supported, as CII and UBL like their names say.
func TestKoSIT(t *testing.T) {
	for _, name := range examples(t) {
		if !strings.HasPrefix(name, "kosit/") {
			continue
		}
		r := detectFile(t, name)
		syntax := SyntaxUBL
		if strings.HasSuffix(name, "_uncefact.xml") {
			syntax = SyntaxCII
		}
		if !r.Supported() || r.Syntax != syntax || r.Name != ProfileXRechnung || r.Version != "3.0" || !r.EInvoice || r.Document != DocumentInvoice {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestSamples(t *testing.T) {
	tests := []struct {
		file, syntax, document, profile, version, reason, warning string
		eInvoice                                                  bool
	}{
		{"cii-facturx-minimum.xml", SyntaxCII, DocumentInvoice, ProfileMinimum, "", "", "no e-invoice", false},
		{"cii-facturx-basicwl.xml", SyntaxCII, DocumentInvoice, ProfileBasicWL, "", "", "no e-invoice", false},
		{"cii-facturx-basic.xml", SyntaxCII, DocumentInvoice, ProfileBasic, "", "", "", true},
		{"cii-facturx-en16931.xml", SyntaxCII, DocumentInvoice, ProfileEN16931, "", "", "", true},
		{"cii-facturx-extended.xml", SyntaxCII, DocumentInvoice, ProfileExtended, "", "", "only the fields of EN 16931", true},
		{"cii-zugferd20-basic.xml", SyntaxCII, DocumentInvoice, ProfileBasic, "2.0", "", "", true},
		{"cii-creditnote.xml", SyntaxCII, DocumentCreditNote, ProfileXRechnung, "3.0", "", "", true},
		{"cii-xrechnung-2.3.xml", SyntaxCII, DocumentInvoice, ProfileXRechnung, "2.3", "", "outdated", true},
		{"cii-xrechnung-4.0.xml", SyntaxCII, DocumentInvoice, ProfileXRechnung, "4.0", "", "newer than", true},
		{"cii-other-cius.xml", SyntaxCII, DocumentInvoice, ProfileEN16931, "", "", "read as EN 16931", true},
		{"cii-unknown-specification.xml", SyntaxCII, DocumentInvoice, ProfileUnknown, "", "is unknown", "", false},
		{"cii-no-specification.xml", SyntaxCII, DocumentInvoice, ProfileUnknown, "", "names no specification", "", false},
		{"ubl-creditnote.xml", SyntaxUBL, DocumentCreditNote, ProfileXRechnung, "3.0", "", "", true},
		{"ubl-peppol.xml", SyntaxUBL, DocumentInvoice, ProfilePeppol, "3.0", "", "", true},
		{"zugferd-1.0.xml", "", "", "", "", "ZUGFeRD 1.0 is not supported", "", false},
		{"not-an-invoice.xml", "", "", "", "", "<Order> in namespace", "", false},
	}
	for _, tt := range tests {
		r := detectFile(t, "samples/"+tt.file)
		if r.Syntax != tt.syntax || r.Document != tt.document || r.Name != tt.profile || r.Version != tt.version || r.EInvoice != tt.eInvoice {
			t.Errorf("%s: %+v", tt.file, r)
		}
		if tt.reason == "" && !r.Supported() || tt.reason != "" && !strings.Contains(r.Reason, tt.reason) {
			t.Errorf("%s: reason %q, want %q", tt.file, r.Reason, tt.reason)
		}
		if tt.warning == "" && len(r.Warnings) > 0 || tt.warning != "" && !strings.Contains(strings.Join(r.Warnings, "\n"), tt.warning) {
			t.Errorf("%s: warnings %q, want %q", tt.file, r.Warnings, tt.warning)
		}
	}
}

func TestRefused(t *testing.T) {
	tests := []struct{ doc, err string }{
		{`<?xml version="1.0"?><!DOCTYPE x [<!ENTITY e SYSTEM "file:///etc/passwd">]><x>&e;</x>`, "document type declaration"},
		{`<a><b></a>`, "not well-formed XML: line 1"},
		{`<a/><b/>`, "more than one root element"},
		{`<?xml version="1.0" encoding="ISO-8859-1"?><a/>`, `encoding "ISO-8859-1" is not supported`},
		{`<?xml version="1.0"?>`, "no root element"},
		{strings.Repeat("<a>", 65) + strings.Repeat("</a>", 65), "deeper than 64 levels"},
	}
	for _, tt := range tests {
		data, err := xmlsafe.Prepare([]byte(tt.doc), xmlsafe.DefaultLimits)
		if err == nil {
			_, err = Detect(data, xmlsafe.DefaultLimits)
		}
		if err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%.40s: err = %v, want %q", tt.doc, err, tt.err)
		}
	}
}

func TestProfileOf(t *testing.T) {
	tests := []struct {
		id, name, version string
		extension         bool
	}{
		{"urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0#conformant#urn:xeinkauf.de:kosit:extension:xrechnung_3.0", ProfileXRechnung, "3.0", true},
		{"urn:cen.eu:en16931:2017#compliant#urn:xoev-de:kosit:standard:xrechnung_2.3#conformant#urn:xoev-de:kosit:extension:xrechnung_2.3", ProfileXRechnung, "2.3", true},
		{" urn:cen.eu:en16931:2017 ", ProfileEN16931, "", false},
		{"urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0", ProfilePeppol, "3.0", false},
		{"urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_10.0", ProfileXRechnung, "10.0", false},
		{"", ProfileUnknown, "", false},
	}
	for _, tt := range tests {
		p := ProfileOf(tt.id)
		if p.Name != tt.name || p.Version != tt.version || p.Extension != tt.extension {
			t.Errorf("%s: %+v", tt.id, p)
		}
	}
	if w := ProfileOf("urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_10.0").Warnings; len(w) != 1 || !strings.Contains(w[0], "newer") {
		t.Errorf("10.0: %q", w)
	}
}

func FuzzDetect(f *testing.F) {
	for _, name := range []string{
		"samples/cii-creditnote.xml", "samples/ubl-peppol.xml", "samples/zugferd-1.0.xml",
		"kosit/business-cases/standard/01.01a-INVOICE_uncefact.xml", "kosit/business-cases/standard/01.01a-INVOICE_ubl.xml",
	} {
		data, err := os.ReadFile(filepath.Join(testdata, name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte(`<!DOCTYPE a><a/>`))
	lim := xmlsafe.Limits{MaxSize: 1 << 20, MaxDepth: 16, MaxElements: 1000, MaxText: 1 << 16}
	f.Fuzz(func(t *testing.T, data []byte) {
		data, err := xmlsafe.Prepare(data, lim)
		if err != nil {
			return
		}
		r, err := Detect(data, lim)
		if err != nil {
			return
		}
		if r.Supported() && (r.Syntax == "" || r.Document == "" || r.Name == "" || r.Name == ProfileUnknown) {
			t.Errorf("supported but incomplete: %+v", r)
		}
	})
}
