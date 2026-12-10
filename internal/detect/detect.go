// Package detect finds out what kind of e-invoice an XML document is: syntax (CII or
// UBL), document (invoice or credit note), standard, profile and version. It reads the
// whole document with the limits of xmlsafe, so a broken document fails here already.
package detect

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
)

// Namespaces of the root elements.
const (
	NSCII         = "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"
	NSRAM         = "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"
	NSUBLInvoice  = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	NSUBLCredit   = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" //nolint:gosec // a namespace, no credential
	NSCBC         = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	NSZUGFeRD1    = "urn:ferd:CrossIndustryDocument:invoice:1p0"
	nsCIIDocument = "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice"
)

// Syntaxes and documents.
const (
	SyntaxCII = "CII"
	SyntaxUBL = "UBL"

	DocumentInvoice    = "Invoice"
	DocumentCreditNote = "CreditNote"
)

// Result describes a document.
type Result struct {
	Syntax          string
	Document        string
	TypeCode        string
	Specification   string // the identifier of the specification (BT-24)
	BusinessProcess string // BT-23
	Profile
	// Reason says why a document is not supported; empty if it is.
	Reason string
}

// Supported reports whether the document is an invoice the plugin can read.
func (r Result) Supported() bool { return r.Reason == "" }

// Detect reads a document checked with xmlsafe.Prepare and describes it.
func Detect(data []byte, lim xmlsafe.Limits) (Result, error) {
	d := xmlsafe.NewDecoder(data, lim)
	var r Result
	var path []xml.Name
	var text strings.Builder
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(path) == 0 {
				r = root(t.Name)
			}
			path = append(path, t.Name)
			text.Reset()
		case xml.CharData:
			if len(path) <= 4 {
				text.Write(t)
			}
		case xml.EndElement:
			r.take(path, strings.TrimSpace(text.String()))
			path = path[:len(path)-1]
			text.Reset()
		}
	}
	r.finish()
	return r, nil
}

func root(n xml.Name) Result {
	switch {
	case n.Space == NSCII && n.Local == "CrossIndustryInvoice":
		return Result{Syntax: SyntaxCII}
	case n.Space == NSUBLInvoice && n.Local == "Invoice":
		return Result{Syntax: SyntaxUBL, Document: DocumentInvoice}
	case n.Space == NSUBLCredit && n.Local == "CreditNote":
		return Result{Syntax: SyntaxUBL, Document: DocumentCreditNote}
	case n.Space == NSZUGFeRD1:
		return Result{Reason: "ZUGFeRD 1.0 is not supported; only ZUGFeRD 2.0 and later (Factur-X, EN 16931)"}
	case strings.HasPrefix(n.Space, nsCIIDocument):
		return Result{Reason: "the document is Cross Industry Invoice in another version than D16B (namespace " + n.Space + "); only D16B (…:100) is supported"}
	case n.Space == "":
		return Result{Reason: "the root element <" + n.Local + "> has no namespace; it is no e-invoice (CII or UBL)"}
	}
	return Result{Reason: "the root element <" + n.Local + "> in namespace " + n.Space + " is no e-invoice (CII or UBL)"}
}

// take collects the values that describe the document.
func (r *Result) take(path []xml.Name, value string) {
	if r.Reason != "" {
		return
	}
	switch r.Syntax {
	case SyntaxCII:
		switch {
		case is(path, NSCII+" ExchangedDocumentContext", NSRAM+" GuidelineSpecifiedDocumentContextParameter", NSRAM+" ID"):
			r.Specification = value
		case is(path, NSCII+" ExchangedDocumentContext", NSRAM+" BusinessProcessSpecifiedDocumentContextParameter", NSRAM+" ID"):
			r.BusinessProcess = value
		case is(path, NSCII+" ExchangedDocument", NSRAM+" TypeCode"):
			r.TypeCode = value
		}
	case SyntaxUBL:
		if len(path) != 2 || path[1].Space != NSCBC {
			return
		}
		switch path[1].Local {
		case "CustomizationID":
			r.Specification = value
		case "ProfileID":
			r.BusinessProcess = value
		case "InvoiceTypeCode", "CreditNoteTypeCode":
			r.TypeCode = value
		}
	}
}

// is reports whether path is the root element followed by the given elements
// ("namespace local").
func is(path []xml.Name, names ...string) bool {
	if len(path) != len(names)+1 {
		return false
	}
	for i, n := range names {
		if path[i+1].Space+" "+path[i+1].Local != n {
			return false
		}
	}
	return true
}

func (r *Result) finish() {
	if r.Reason != "" {
		return
	}
	if r.Syntax == SyntaxCII {
		r.Document = DocumentInvoice
		if creditNoteCodes[r.TypeCode] {
			r.Document = DocumentCreditNote
		}
	}
	if r.Specification == "" {
		r.Reason = "the document names no specification (BT-24: " + specificationElement(r.Syntax) + ")"
		r.Profile = Profile{Name: ProfileUnknown}
		return
	}
	r.Profile = ProfileOf(r.Specification)
	if r.Name == ProfileUnknown {
		r.Reason = "the specification " + r.Specification + " is unknown"
	}
}

func specificationElement(syntax string) string {
	if syntax == SyntaxCII {
		return "GuidelineSpecifiedDocumentContextParameter/ID"
	}
	return "CustomizationID"
}

// creditNoteCodes are the codes of UNTDID 1001 that EN 16931 counts as credit notes.
var creditNoteCodes = map[string]bool{
	"81": true, "83": true, "261": true, "262": true, "296": true, "308": true, "381": true, "396": true,
	"420": true, "458": true, "532": true,
}
