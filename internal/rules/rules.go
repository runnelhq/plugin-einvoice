// Package rules checks an invoice of the model against the business rules of EN 16931. It is
// a simplified check without Schematron: where it checks the same rule as the official
// validation, it uses the same ID (BR-…, BR-CO-…, BR-DEC-…, BR-S-… and so on), so a message
// can be looked up and compared with the KoSIT validator. Own checks of formats have IDs
// starting with EINV-.
package rules

import (
	"fmt"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// Severities of a message.
const (
	Error   = "error"
	Warning = "warning"
)

// Message is a finding of the check.
type Message struct {
	Rule     string `json:"rule" doc:"ID of the rule, e.g. BR-CO-15 (EN 16931) or EINV-DATE (own check of a format)"`
	Severity string `json:"severity" doc:"error or warning"`
	Term     string `json:"term" doc:"Business term of EN 16931 the rule is about, e.g. BT-112; empty if several"`
	Path     string `json:"path" doc:"Place in the result of einvoice.read, e.g. totals.gross or lines[0].quantity (lines from 0); empty for the whole invoice"`
	Text     string `json:"text" doc:"What is wrong, in English"`
}

// Options are facts about the document that are not in the model.
type Options struct {
	Specification string // BT-24 as written
	// Profile as einvoice.detect tells it: XRECHNUNG adds the rules of XRechnung, MINIMUM and
	// BASICWL are no e-invoice, EXTENDED is checked like EN 16931.
	Profile string
	// Extension: the invoice uses the extension of XRechnung, whose own rules (BR-DEX-*)
	// replace some of EN 16931, e.g. third party payments change the amount due.
	Extension bool
}

// checker collects the messages of one invoice.
type checker struct {
	inv  *invoice.Invoice
	opt  Options
	msgs []Message
}

func (c *checker) fail(rule, term, path, format string, args ...any) {
	c.msgs = append(c.msgs, Message{Rule: rule, Severity: Error, Term: term, Path: path, Text: fmt.Sprintf(format, args...)})
}

// Check checks the invoice and returns the messages, errors and warnings in the order of the
// rules.
func Check(inv *invoice.Invoice, o Options) []Message {
	c := &checker{inv: inv, opt: o}
	if !c.profile() {
		return c.msgs
	}
	c.formats()
	c.mandatory(o)
	c.lines()
	c.allowances()
	c.parties()
	c.payment()
	c.totals()
	c.decimals()
	c.codes()
	c.vat()
	if o.Profile == ProfileXRechnung {
		c.xrechnung()
	}
	return c.msgs
}

// Valid reports whether there is no error among the messages.
func Valid(msgs []Message) bool {
	return !slices.ContainsFunc(msgs, func(m Message) bool { return m.Severity == Error })
}

// --- decimal numbers ---

// num is the value of an amount; ok is false if it is empty or no decimal number.
func num(a invoice.Amount) (*big.Rat, bool) {
	if !a.Valid() {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(a.Text)
	return r, ok
}

// numOr0 is the value of an amount, 0 if it is empty or no number.
func numOr0(a invoice.Amount) *big.Rat {
	if r, ok := num(a); ok {
		return r
	}
	return new(big.Rat)
}

var (
	hundred = big.NewRat(100, 1)
	half    = big.NewRat(1, 2)
	one     = big.NewRat(1, 1)
)

// round2 rounds to two decimals like round() in XPath: halves upwards (towards +∞).
func round2(r *big.Rat) *big.Rat { return roundTo(r, hundred) }

// round0 rounds to an integer like round() in XPath.
func round0(r *big.Rat) *big.Rat { return roundTo(r, one) }

func roundTo(r, scale *big.Rat) *big.Rat {
	x := new(big.Rat).Mul(r, scale)
	x.Add(x, half)
	q := new(big.Int).Div(x.Num(), x.Denom()) // Euclidean: floor for a positive denominator
	return new(big.Rat).Quo(new(big.Rat).SetInt(q), scale)
}

func add(rs ...*big.Rat) *big.Rat {
	s := new(big.Rat)
	for _, r := range rs {
		s.Add(s, r)
	}
	return s
}

func neg(r *big.Rat) *big.Rat { return new(big.Rat).Neg(r) }

func abs(r *big.Rat) *big.Rat { return new(big.Rat).Abs(r) }

// near reports whether a lies strictly within ±1 of b, the tolerance of the rules on VAT
// amounts.
func near(a, b *big.Rat) bool {
	d := new(big.Rat).Sub(a, b)
	return d.Abs(d).Cmp(one) < 0
}

// show writes an amount for a message, with two decimals.
func show(r *big.Rat) string { return r.FloatString(2) }

// decimals counts the digits after the point of an amount.
func decimalPlaces(a invoice.Amount) int {
	_, frac, ok := strings.Cut(a.Text, ".")
	if !ok {
		return 0
	}
	return len(frac)
}

// --- formats ---

var amountType = reflect.TypeFor[invoice.Amount]()

// dateFields are the JSON names of the fields that hold dates.
var dateFields = map[string]bool{"date": true, "dueDate": true, "taxPointDate": true, "start": true, "end": true}

// formats checks every amount (a decimal number with a point) and every date (YYYY-MM-DD) of
// the invoice and its lines.
func (c *checker) formats() {
	c.walk(reflect.ValueOf(c.inv).Elem(), "")
	for i := range c.inv.Lines {
		c.walk(reflect.ValueOf(&c.inv.Lines[i]).Elem(), fmt.Sprintf("lines[%d].", i))
	}
}

func (c *checker) walk(v reflect.Value, prefix string) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		fv, path := v.Field(i), prefix+name
		switch {
		case f.Type == amountType:
			c.decimal(f.Tag.Get("bt"), path, fv.Interface().(invoice.Amount))
		case f.Type.Kind() == reflect.Struct:
			c.walk(fv, path+".")
		case f.Type.Kind() == reflect.Slice && f.Type.Elem().Kind() == reflect.Struct:
			for j := range fv.Len() {
				c.walk(fv.Index(j), fmt.Sprintf("%s[%d].", path, j))
			}
		case f.Type.Kind() == reflect.String && dateFields[name]:
			c.date(f.Tag.Get("bt"), path, fv.String())
		}
	}
}

func (c *checker) decimal(term, path string, a invoice.Amount) {
	if a.Text != "" && !a.Valid() {
		c.fail("EINV-DECIMAL", term, path, "%q is not a decimal number with a point", a.Text)
	}
}

func (c *checker) date(term, path, s string) {
	if s == "" {
		return
	}
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		c.fail("EINV-DATE", term, path, "%q is not a valid date", s)
	}
}
