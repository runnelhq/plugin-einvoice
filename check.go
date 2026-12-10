package main

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/rules"
)

type checkConfig struct {
	detectConfig
	FailOnInvalid bool   `json:"failOnInvalid" doc:"Fail the action if the invoice has errors; false: the result has valid false and the messages"`
	Rules         string `json:"rules" doc:"Which messages to report: all (errors and warnings) or errors" schema:"enum=all|errors,default=all"`
}

// checkOutput is the result of einvoice.check.
type checkOutput struct {
	Valid      bool            `json:"valid" doc:"Whether the invoice has no error"`
	Errors     int             `json:"errors" doc:"Number of errors"`
	Warnings   int             `json:"warnings" doc:"Number of warnings"`
	Messages   []rules.Message `json:"messages" doc:"The findings, in the order of the rules; at most 1000"`
	Simplified bool            `json:"simplified" doc:"Always true: the check is simplified, without Schematron; the official validation is the KoSIT validator"`
	Number     string          `json:"number" doc:"Invoice number (BT-1), to name the invoice in reports"`
	Format     format          `json:"format" doc:"The format as einvoice.detect tells it"`
}

// maxMessages is the most messages in the result; errors and warnings count all.
const maxMessages = 1000

// check checks a parsed document; an unsupported document has one error EINV-FORMAT.
func check(doc parsed, onlyErrors bool) checkOutput {
	out := checkOutput{Simplified: true, Format: doc.format, Messages: []rules.Message{}}
	var msgs []rules.Message
	if doc.invoice == nil {
		msgs = []rules.Message{{Rule: "EINV-FORMAT", Severity: rules.Error, Text: "No supported e-invoice: " + doc.format.Error}}
	} else {
		out.Number = doc.invoice.Number
		msgs = rules.Check(doc.invoice, rules.Options{Specification: doc.format.Specification, Profile: doc.format.Profile, Extension: doc.format.Extension})
	}
	for _, m := range msgs {
		if m.Severity == rules.Error {
			out.Errors++
		} else {
			out.Warnings++
			if onlyErrors {
				continue
			}
		}
		if len(out.Messages) < maxMessages {
			out.Messages = append(out.Messages, m)
		}
	}
	out.Valid = out.Errors == 0
	return out
}

// summary names the first errors for the error of failOnInvalid.
func (o checkOutput) summary() string {
	var parts []string
	for _, m := range o.Messages {
		if m.Severity == rules.Error && len(parts) < 3 {
			parts = append(parts, m.Rule+": "+m.Text)
		}
	}
	more := ""
	if o.Errors > len(parts) {
		more = fmt.Sprintf(" (and %d more)", o.Errors-len(parts))
	}
	return fmt.Sprintf("invoice %q is invalid: %s%s", o.Number, strings.Join(parts, "; "), more)
}

func addCheck(p *runnel.Plugin) {
	runnel.AddAction(p, runnel.Action[checkConfig]{
		Type:  "einvoice.check",
		Label: "Check e-invoice",
		Description: "Checks an e-invoice against the business rules of EN 16931 (required terms, totals, VAT categories, " +
			"formats); simplified, without Schematron, with the IDs of the official rules",
		Example: "type: einvoice.check\nwith:\n  path: ${FILE}\n",
		Reference: runnel.Reference{
			Outputs: checkOutputs(),
			Errors: sourceErrors + " With failOnInvalid also when the invoice has errors (the message names the first " +
				"three); with failOnUnsupported when the document is no supported e-invoice. Otherwise such a document " +
				"has valid false and one error EINV-FORMAT.",
			Limits: append(slices.Clone(sourceLimits), "At most 1000 messages; errors and warnings count all."),
		},
		Run: func(_ context.Context, call *runnel.Call, c checkConfig) (any, error) {
			doc, err := parse(call.ProjectDir, c.detectConfig)
			if err != nil {
				return nil, err
			}
			out := check(doc, c.Rules == "errors")
			if c.FailOnInvalid && !out.Valid {
				return nil, fmt.Errorf("%s", out.summary())
			}
			return out, nil
		},
	})
}

func checkOutputs() []runnel.OutputField {
	t := reflect.TypeFor[checkOutput]()
	var out []runnel.OutputField
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		typ := map[reflect.Kind]string{reflect.Bool: "boolean", reflect.Int: "integer", reflect.Slice: "list", reflect.Struct: "object", reflect.String: "string"}[f.Type.Kind()]
		out = append(out, runnel.OutputField{Name: "output." + name, Type: typ, Description: f.Tag.Get("doc")})
	}
	out = append(out, describeFields(reflect.TypeFor[rules.Message](), "output.messages[].")...)
	return append(out, formatOutputs("output.format.")...)
}
