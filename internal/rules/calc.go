package rules

import (
	"fmt"
	"math/big"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// topLines are the lines that count for the totals: sub-lines of XRechnung are part of their
// line.
func (c *checker) topLines() []invoice.Line {
	var out []invoice.Line
	for _, l := range c.inv.Lines {
		if l.ParentID == "" {
			out = append(out, l)
		}
	}
	return out
}

// sumOf adds the amounts of the allowances (charge false) or charges (charge true).
func sumOf(list []invoice.Allowance, charge bool) (*big.Rat, bool) {
	s, found := new(big.Rat), false
	for _, a := range list {
		if a.Charge == charge {
			s.Add(s, numOr0(a.Amount))
			found = true
		}
	}
	return s, found
}

// equal reports a total that differs from what it is computed from.
func (c *checker) equal(rule, term, path string, got invoice.Amount, want *big.Rat, how string) {
	g, ok := num(got)
	if !ok || g.Cmp(want) == 0 {
		return
	}
	c.fail(rule, term, path, "%s is %s, but %s is %s", path, got.Text, how, show(want))
}

// totals checks the arithmetic of the document totals and the VAT breakdown (BR-CO-10 to
// BR-CO-17), rounded to two decimals like the official rules.
func (c *checker) totals() {
	inv, t := c.inv, c.inv.Totals
	lines := new(big.Rat)
	for _, l := range c.topLines() {
		lines.Add(lines, numOr0(l.Amount))
	}
	c.equal("BR-CO-10", "BT-106", "totals.lineTotal", t.LineTotal, round2(lines), "the sum of the line net amounts")

	allowances, hasAllowances := sumOf(inv.AllowanceCharges, false)
	charges, hasCharges := sumOf(inv.AllowanceCharges, true)
	if hasAllowances || t.AllowanceTotal.Text != "" {
		c.equal("BR-CO-11", "BT-107", "totals.allowanceTotal", t.AllowanceTotal, round2(allowances), "the sum of the allowances")
		if t.AllowanceTotal.Text == "" {
			c.fail("BR-CO-11", "BT-107", "totals.allowanceTotal", "Sum of allowances is missing, the allowances add up to %s", show(round2(allowances)))
		}
	}
	if hasCharges || t.ChargeTotal.Text != "" {
		c.equal("BR-CO-12", "BT-108", "totals.chargeTotal", t.ChargeTotal, round2(charges), "the sum of the charges")
		if t.ChargeTotal.Text == "" {
			c.fail("BR-CO-12", "BT-108", "totals.chargeTotal", "Sum of charges is missing, the charges add up to %s", show(round2(charges)))
		}
	}
	if lineTotal, ok := num(t.LineTotal); ok {
		net := add(lineTotal, neg(numOr0(t.AllowanceTotal)), numOr0(t.ChargeTotal))
		c.equal("BR-CO-13", "BT-109", "totals.net", t.Net, round2(net), "lineTotal - allowanceTotal + chargeTotal")
	}
	if len(inv.Taxes) > 0 {
		taxes := new(big.Rat)
		for _, x := range inv.Taxes {
			taxes.Add(taxes, numOr0(x.Amount))
		}
		c.equal("BR-CO-14", "BT-110", "totals.tax", t.Tax, round2(taxes), "the sum of the VAT amounts of the breakdown")
	}
	if net, ok := num(t.Net); ok {
		c.equal("BR-CO-15", "BT-112", "totals.gross", t.Gross, round2(add(net, numOr0(t.Tax))), "net + tax")
	}
	if gross, ok := num(t.Gross); ok && !c.opt.Extension {
		due := add(gross, neg(numOr0(t.Prepaid)), numOr0(t.Rounding))
		c.equal("BR-CO-16", "BT-115", "totals.due", t.Due, round2(due), "gross - prepaid + rounding")
	}
	for i, x := range inv.Taxes {
		c.taxAmount("BR-CO-17", i, x)
	}
}

// taxAmount checks a VAT amount against base × rate: with a rate of 0 the amount is 0,
// otherwise it may differ by less than 1 from the rounded product (the tolerance of the
// official rules).
func (c *checker) taxAmount(rule string, i int, x invoice.Tax) {
	rate, ok1 := num(x.Rate)
	base, ok2 := num(x.Base)
	amount, ok3 := num(x.Amount)
	if !ok1 || !ok2 || !ok3 {
		return
	}
	path := fmt.Sprintf("taxes[%d].amount", i)
	if round0(rate).Sign() == 0 {
		if round0(amount).Sign() != 0 {
			c.fail(rule, "BT-117", path, "VAT amount %s with rate %s should be 0", x.Amount.Text, x.Rate.Text)
		}
		return
	}
	want := round2(new(big.Rat).Mul(abs(base), new(big.Rat).Quo(rate, hundred)))
	if !near(abs(amount), want) {
		c.fail(rule, "BT-117", path, "VAT amount %s does not match base %s × rate %s%% = %s", x.Amount.Text, x.Base.Text, x.Rate.Text, show(want))
	}
}

// decimalRules are the amounts with at most two decimals (BR-DEC-*).
func (c *checker) decimals() {
	t := c.inv.Totals
	for _, d := range []struct {
		rule, term, path string
		a                invoice.Amount
	}{
		{"BR-DEC-09", "BT-106", "totals.lineTotal", t.LineTotal}, {"BR-DEC-10", "BT-107", "totals.allowanceTotal", t.AllowanceTotal},
		{"BR-DEC-11", "BT-108", "totals.chargeTotal", t.ChargeTotal}, {"BR-DEC-12", "BT-109", "totals.net", t.Net},
		{"BR-DEC-13", "BT-110", "totals.tax", t.Tax}, {"BR-DEC-14", "BT-112", "totals.gross", t.Gross},
		{"BR-DEC-15", "BT-111", "totals.taxInTaxCurrency", t.TaxInTaxCurrency}, {"BR-DEC-16", "BT-113", "totals.prepaid", t.Prepaid},
		{"BR-DEC-17", "BT-114", "totals.rounding", t.Rounding}, {"BR-DEC-18", "BT-115", "totals.due", t.Due},
	} {
		c.twoDecimals(d.rule, d.term, d.path, d.a)
	}
	for i, x := range c.inv.Taxes {
		c.twoDecimals("BR-DEC-19", "BT-116", fmt.Sprintf("taxes[%d].base", i), x.Base)
		c.twoDecimals("BR-DEC-20", "BT-117", fmt.Sprintf("taxes[%d].amount", i), x.Amount)
	}
	c.allowanceDecimals(c.inv.AllowanceCharges, "allowanceCharges", [2][4]string{
		{"BR-DEC-01", "BT-92", "BR-DEC-02", "BT-93"}, {"BR-DEC-05", "BT-99", "BR-DEC-06", "BT-100"},
	})
	for i, l := range c.inv.Lines {
		p := fmt.Sprintf("lines[%d].", i)
		c.twoDecimals("BR-DEC-23", "BT-131", p+"lineAmount", l.Amount)
		c.allowanceDecimals(l.AllowanceCharges, p+"allowanceCharges", [2][4]string{
			{"BR-DEC-24", "BT-136", "BR-DEC-25", "BT-137"}, {"BR-DEC-27", "BT-141", "BR-DEC-28", "BT-142"},
		})
	}
}

// allowanceDecimals checks amount and base of allowances (ids[0]) and charges (ids[1]).
func (c *checker) allowanceDecimals(list []invoice.Allowance, path string, ids [2][4]string) {
	for i, a := range list {
		id := ids[0]
		if a.Charge {
			id = ids[1]
		}
		p := fmt.Sprintf("%s[%d].", path, i)
		c.twoDecimals(id[0], id[1], p+"amount", a.Amount)
		c.twoDecimals(id[2], id[3], p+"base", a.Base)
	}
}

func (c *checker) twoDecimals(rule, term, path string, a invoice.Amount) {
	if a.Valid() && decimalPlaces(a) > 2 {
		c.fail(rule, term, path, "%s has more than two decimals", a.Text)
	}
}
