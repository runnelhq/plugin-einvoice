package main

import (
	"context"
	"errors"

	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/detect"
)

type detectConfig struct {
	source
	FailOnUnsupported bool `json:"failOnUnsupported" doc:"Fail the action if the document is no supported e-invoice; false: the result has supported false and the reason in error"`
}

// format is the result of einvoice.detect; einvoice.read repeats it.
type format struct {
	Supported       bool     `json:"supported"`
	EInvoice        bool     `json:"eInvoice"`
	Syntax          string   `json:"syntax"`
	Document        string   `json:"document"`
	TypeCode        string   `json:"typeCode"`
	Standard        string   `json:"standard"`
	Profile         string   `json:"profile"`
	Version         string   `json:"version"`
	Extension       bool     `json:"extension"`
	Specification   string   `json:"specification"`
	BusinessProcess string   `json:"businessProcess"`
	Warnings        []string `json:"warnings"`
	Error           string   `json:"error"`
}

func formatOf(r detect.Result) format {
	f := format{
		Supported: r.Supported(), EInvoice: r.EInvoice, Syntax: r.Syntax, Document: r.Document, TypeCode: r.TypeCode,
		Standard: r.Standard, Profile: r.Name, Version: r.Version, Extension: r.Extension,
		Specification: r.Specification, BusinessProcess: r.BusinessProcess, Warnings: r.Warnings, Error: r.Reason,
	}
	if f.Warnings == nil {
		f.Warnings = []string{}
	}
	return f
}

// formatOutputs describes format with the prefix of its place in the result.
func formatOutputs(prefix string) []runnel.OutputField {
	return []runnel.OutputField{
		{Name: prefix + "supported", Type: "boolean", Description: "Whether the document is an e-invoice the plugin reads"},
		{Name: prefix + "eInvoice", Type: "boolean", Description: "Whether the profile is an e-invoice after EN 16931; false for MINIMUM and BASIC WL"},
		{Name: prefix + "syntax", Type: "string", Description: "CII or UBL; empty if not supported"},
		{Name: prefix + "document", Type: "string", Description: "Invoice or CreditNote"},
		{Name: prefix + "typeCode", Type: "string", Description: "Type of the invoice (BT-3, UNTDID 1001), e.g. 380 invoice or 381 credit note"},
		{Name: prefix + "standard", Type: "string", Description: "XRechnung, ZUGFeRD/Factur-X, Peppol BIS Billing or EN 16931"},
		{Name: prefix + "profile", Type: "string", Description: "XRECHNUNG, EN16931, BASIC, BASICWL, MINIMUM, EXTENDED, PEPPOL or UNKNOWN"},
		{Name: prefix + "version", Type: "string", Description: "Version of the standard, e.g. 3.0 for XRechnung; empty where the document does not tell"},
		{Name: prefix + "extension", Type: "boolean", Description: "Whether the invoice uses the extension of XRechnung"},
		{Name: prefix + "specification", Type: "string", Description: "Identifier of the specification (BT-24) as written"},
		{Name: prefix + "businessProcess", Type: "string", Description: "Identifier of the business process (BT-23) as written"},
		{Name: prefix + "warnings", Type: "list", Description: "Notes on the format, e.g. an outdated version or a profile that is no e-invoice"},
		{Name: prefix + "error", Type: "string", Description: "Why the document is not supported; empty if it is"},
	}
}

func addDetect(p *runnel.Plugin) {
	runnel.AddAction(p, runnel.Action[detectConfig]{
		Type:  "einvoice.detect",
		Label: "Detect e-invoice format",
		Description: "Tells syntax (CII or UBL), standard (XRechnung, ZUGFeRD/Factur-X, Peppol), profile and version " +
			"of an e-invoice in XML",
		Example: "type: einvoice.detect\nwith:\n  path: ${FILE}\n",
		Reference: runnel.Reference{
			Outputs: formatOutputs("output."),
			Errors: sourceErrors + " With failOnUnsupported also when the document is well-formed XML but no supported " +
				"e-invoice (e.g. another root element, ZUGFeRD 1.0 or an unknown specification); otherwise the result " +
				"has supported false and the reason in error.",
			Limits: sourceLimits,
		},
		Run: func(_ context.Context, call *runnel.Call, c detectConfig) (any, error) {
			data, lim, err := c.load(call.ProjectDir)
			if err != nil {
				return nil, err
			}
			r, err := detect.Detect(data, lim)
			if err != nil {
				return nil, err
			}
			if !r.Supported() && c.FailOnUnsupported {
				return nil, errors.New("no supported e-invoice: " + r.Reason)
			}
			return formatOf(r), nil
		},
	})
}
