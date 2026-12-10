package main

import (
	"context"
	"errors"
	"reflect"
	"strings"

	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/cii"
	"github.com/runnelhq/plugin-einvoice/internal/detect"
	"github.com/runnelhq/plugin-einvoice/internal/invoice"
	"github.com/runnelhq/plugin-einvoice/internal/ubl"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

type readConfig struct {
	detectConfig
	Amounts string `json:"amounts" doc:"How amounts, quantities and percentages are written: text (exact as in the invoice, e.g. 1190.00) or number" schema:"enum=text|number,default=text"`
}

// readOutput is the result of einvoice.read: the header of the invoice, the number of lines
// and the format.
type readOutput struct {
	*invoice.Invoice
	LineCount int    `json:"lineCount" doc:"Number of invoice lines"`
	Format    format `json:"format" doc:"The format as einvoice.detect tells it"`
}

// parsed is a document read into the model.
type parsed struct {
	format  format
	invoice *invoice.Invoice // nil if the document is not supported
}

// parse loads, detects and reads a document.
func parse(projectDir string, c detectConfig) (parsed, error) {
	data, lim, err := c.load(projectDir)
	if err != nil {
		return parsed{}, err
	}
	r, err := detect.Detect(data, lim)
	if err != nil {
		return parsed{}, err
	}
	out := parsed{format: formatOf(r)}
	if !r.Supported() {
		if c.FailOnUnsupported {
			return parsed{}, errors.New("no supported e-invoice: " + r.Reason)
		}
		return out, nil
	}
	root, err := xmltree.Parse(data, lim)
	if err != nil {
		return parsed{}, err
	}
	switch r.Syntax {
	case detect.SyntaxCII:
		out.invoice = cii.Read(root)
	case detect.SyntaxUBL:
		out.invoice = ubl.Read(root)
	}
	return out, nil
}

func addRead(p *runnel.Plugin) {
	runnel.AddAction(p, runnel.Action[readConfig]{
		Type:  "einvoice.read",
		Label: "Read e-invoice",
		Description: "Reads the header of an e-invoice (number, dates, parties, payment, taxes, totals) with the names " +
			"of EN 16931, the same for CII and UBL",
		Example: "type: einvoice.read\nwith:\n  path: ${FILE}\n  failOnUnsupported: true\n",
		Reference: runnel.Reference{
			Outputs: readOutputs(),
			Errors: sourceErrors + " With failOnUnsupported also when the document is no supported e-invoice; otherwise " +
				"the result has format.supported false, the reason in format.error and empty fields.",
			Limits: sourceLimits,
		},
		Run: func(_ context.Context, call *runnel.Call, c readConfig) (any, error) {
			doc, err := parse(call.ProjectDir, c.detectConfig)
			if err != nil {
				return nil, err
			}
			out := &readOutput{Invoice: doc.invoice, Format: doc.format}
			if out.Invoice == nil {
				out.Invoice = &invoice.Invoice{}
			}
			out.LineCount = len(out.Lines)
			invoice.PrepareOutput(out, c.Amounts == "number")
			return out, nil
		},
	})
}

// readOutputs describes the result of einvoice.read from the tags of the model.
func readOutputs() []runnel.OutputField {
	out := describeFields(reflect.TypeFor[invoice.Invoice](), "output.")
	out = append(out, runnel.OutputField{Name: "output.lineCount", Type: "integer", Description: "Number of invoice lines"})
	out = append(out, runnel.OutputField{Name: "output.format", Type: "object", Description: "The format as einvoice.detect tells it"})
	return append(out, formatOutputs("output.format.")...)
}

var amountType = reflect.TypeFor[invoice.Amount]()

// describeFields describes the fields of a struct of the model with their tags json, doc and
// bt, nested structs and lists included.
func describeFields(t reflect.Type, prefix string) []runnel.OutputField {
	var out []runnel.OutputField
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		desc := f.Tag.Get("doc")
		if bt := f.Tag.Get("bt"); bt != "" {
			desc += " (" + bt + ")"
		}
		path := prefix + name
		ft := f.Type
		switch {
		case ft == amountType:
			out = append(out, runnel.OutputField{Name: path, Type: "any", Description: desc + "; text or, with amounts number, a number"})
		case ft.Kind() == reflect.Slice:
			out = append(out, runnel.OutputField{Name: path, Type: "list", Description: desc})
			out = append(out, describeFields(ft.Elem(), path+"[].")...)
		case ft.Kind() == reflect.Struct:
			out = append(out, runnel.OutputField{Name: path, Type: "object", Description: desc})
			out = append(out, describeFields(ft, path+".")...)
		case ft.Kind() == reflect.Bool:
			out = append(out, runnel.OutputField{Name: path, Type: "boolean", Description: desc})
		default:
			out = append(out, runnel.OutputField{Name: path, Type: "string", Description: desc})
		}
	}
	return out
}
