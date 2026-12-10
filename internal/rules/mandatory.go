package rules

import (
	"fmt"
	"reflect"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// required reports a missing value.
type required struct {
	rule, term, path, what string
	value                  string
}

func (c *checker) require(rs ...required) {
	for _, r := range rs {
		if r.value == "" {
			c.fail(r.rule, r.term, r.path, "%s is missing", r.what)
		}
	}
}

// mandatory checks the terms every invoice has (BR-01 to BR-16, BR-53, BR-CO-18).
func (c *checker) mandatory(o Options) {
	inv := c.inv
	t := inv.Totals
	c.require(
		required{"BR-01", "BT-24", "format.specification", "Specification identifier", o.Specification},
		required{"BR-02", "BT-1", "number", "Invoice number", inv.Number},
		required{"BR-03", "BT-2", "date", "Invoice issue date", inv.Date},
		required{"BR-04", "BT-3", "typeCode", "Invoice type code", inv.TypeCode},
		required{"BR-05", "BT-5", "currency", "Invoice currency code", inv.Currency},
		required{"BR-06", "BT-27", "seller.name", "Seller name", inv.Seller.Name},
		required{"BR-07", "BT-44", "buyer.name", "Buyer name", inv.Buyer.Name},
		required{"BR-12", "BT-106", "totals.lineTotal", "Sum of invoice line net amounts", t.LineTotal.Text},
		required{"BR-13", "BT-109", "totals.net", "Invoice total amount without VAT", t.Net.Text},
		required{"BR-14", "BT-112", "totals.gross", "Invoice total amount with VAT", t.Gross.Text},
		required{"BR-15", "BT-115", "totals.due", "Amount due for payment", t.Due.Text},
	)
	// An address without any data cannot be told from a missing one (BR-08, BR-10): both are
	// reported as a missing country code.
	c.require(
		required{"BR-09", "BT-40", "seller.address.country", "Seller country code", inv.Seller.Address.Country},
		required{"BR-11", "BT-55", "buyer.address.country", "Buyer country code", inv.Buyer.Address.Country},
	)
	if len(inv.Lines) == 0 {
		c.fail("BR-16", "BG-25", "lines", "The invoice has no line")
	}
	if inv.TaxCurrency != "" && inv.TaxCurrency != inv.Currency {
		c.require(required{"BR-53", "BT-111", "totals.taxInTaxCurrency", "Total VAT amount in accounting currency (BT-6 is " + inv.TaxCurrency + ")", inv.Totals.TaxInTaxCurrency.Text})
	}
	if len(inv.Taxes) == 0 {
		c.fail("BR-CO-18", "BG-23", "taxes", "The invoice has no VAT breakdown")
	}
	for i, tax := range inv.Taxes {
		p := fmt.Sprintf("taxes[%d].", i)
		c.require(
			required{"BR-45", "BT-116", p + "base", "VAT category taxable amount", tax.Base.Text},
			required{"BR-46", "BT-117", p + "amount", "VAT category tax amount", tax.Amount.Text},
			required{"BR-47", "BT-118", p + "category", "VAT category code", tax.Category},
		)
		if tax.Category != "O" {
			c.require(required{"BR-48", "BT-119", p + "rate", "VAT category rate", tax.Rate.Text})
		}
	}
	for i, r := range inv.PrecedingInvoices {
		c.require(required{"BR-55", "BT-25", fmt.Sprintf("precedingInvoices[%d].number", i), "Preceding invoice reference", r.Number})
	}
	c.period("BR-29", "BT-74", "period", inv.Period)
}

// period checks that a period does not end before it starts.
func (c *checker) period(rule, term, path string, p invoice.Period) {
	if p.Start != "" && p.End != "" && p.End < p.Start {
		c.fail(rule, term, path+".end", "The period ends (%s) before it starts (%s)", p.End, p.Start)
	}
}

// lines checks the terms of every line (BR-21 to BR-28, BR-30, BR-54, BR-64, BR-65, BR-CO-04).
// Sub-lines of XRechnung have rules of their own (BR-DEX-*); only their formats are checked.
func (c *checker) lines() {
	for i, l := range c.inv.Lines {
		if l.ParentID != "" {
			continue
		}
		p := fmt.Sprintf("lines[%d].", i)
		c.require(
			required{"BR-21", "BT-126", p + "lineId", "Invoice line identifier", l.ID},
			required{"BR-22", "BT-129", p + "quantity", "Invoiced quantity", l.Quantity.Text},
			required{"BR-23", "BT-130", p + "unit", "Unit of measure of the invoiced quantity", l.Unit},
			required{"BR-24", "BT-131", p + "lineAmount", "Invoice line net amount", l.Amount.Text},
			required{"BR-25", "BT-153", p + "itemName", "Item name", l.ItemName},
			required{"BR-26", "BT-146", p + "netPrice", "Item net price", l.NetPrice.Text},
			required{"BR-CO-04", "BT-151", p + "taxCategory", "Invoiced item VAT category code", l.TaxCategory},
		)
		if r, ok := num(l.NetPrice); ok && r.Sign() < 0 {
			c.fail("BR-27", "BT-146", p+"netPrice", "Item net price %s is negative", l.NetPrice.Text)
		}
		if r, ok := num(l.GrossPrice); ok && r.Sign() < 0 {
			c.fail("BR-28", "BT-148", p+"grossPrice", "Item gross price %s is negative", l.GrossPrice.Text)
		}
		c.period("BR-30", "BT-135", p+"period", l.Period)
		c.item(p, l)
		c.allowanceList(l.AllowanceCharges, p+"allowanceCharges", true)
	}
}

// item checks the attributes and identifiers of the item of a line (BR-54, BR-64, BR-65).
func (c *checker) item(p string, l invoice.Line) {
	for j, a := range l.Attributes {
		if a.Name == "" || a.Value == "" {
			c.fail("BR-54", "BG-32", fmt.Sprintf("%sattributes[%d]", p, j), "Item attribute needs a name and a value")
		}
	}
	if l.StandardID.Value != "" && l.StandardID.Scheme == "" {
		c.fail("BR-64", "BT-157", p+"standardId.scheme", "Item standard identifier %q has no scheme", l.StandardID.Value)
	}
	for j, id := range l.Classifications {
		if id.Value != "" && id.Scheme == "" {
			c.fail("BR-65", "BT-158", fmt.Sprintf("%sclassifications[%d].scheme", p, j), "Item classification %q has no scheme", id.Value)
		}
	}
}

// allowances checks the allowances and charges on document level.
func (c *checker) allowances() { c.allowanceList(c.inv.AllowanceCharges, "allowanceCharges", false) }

// allowanceRules are the rule IDs and terms for allowances and charges on document and line
// level: amount, VAT category (document only), reason.
var allowanceRules = map[[2]bool][3]required{
	{false, false}: {{rule: "BR-31", term: "BT-92"}, {rule: "BR-32", term: "BT-95"}, {rule: "BR-33", term: "BT-97"}},
	{false, true}:  {{rule: "BR-36", term: "BT-99"}, {rule: "BR-37", term: "BT-102"}, {rule: "BR-38", term: "BT-104"}},
	{true, false}:  {{rule: "BR-41", term: "BT-136"}, {}, {rule: "BR-42", term: "BT-139"}},
	{true, true}:   {{rule: "BR-43", term: "BT-141"}, {}, {rule: "BR-44", term: "BT-144"}},
}

func (c *checker) allowanceList(list []invoice.Allowance, path string, line bool) {
	for i, a := range list {
		p := fmt.Sprintf("%s[%d].", path, i)
		kind := "allowance"
		if a.Charge {
			kind = "charge"
		}
		r := allowanceRules[[2]bool{line, a.Charge}]
		c.require(required{r[0].rule, r[0].term, p + "amount", "Amount of the " + kind, a.Amount.Text})
		if !line {
			c.require(required{r[1].rule, r[1].term, p + "taxCategory", "VAT category code of the " + kind, a.TaxCategory})
		}
		if a.Reason == "" && a.ReasonCode == "" {
			c.fail(r[2].rule, r[2].term, p+"reason", "The %s needs a reason or a reason code", kind)
		}
	}
}

// parties checks seller, payee and tax representative (BR-17 to BR-20, BR-56, BR-62, BR-63,
// BR-CO-09, BR-CO-26).
func (c *checker) parties() {
	inv := c.inv
	if s := inv.Seller; s.VATID == "" && s.LegalID.Value == "" && len(s.IDs) == 0 {
		c.fail("BR-CO-26", "BT-29", "seller", "The seller needs an identifier, a legal registration identifier or a VAT identifier")
	}
	if inv.Seller.ElectronicAddress.Value != "" && inv.Seller.ElectronicAddress.Scheme == "" {
		c.fail("BR-62", "BT-34", "seller.electronicAddress.scheme", "Seller electronic address has no scheme")
	}
	if inv.Buyer.ElectronicAddress.Value != "" && inv.Buyer.ElectronicAddress.Scheme == "" {
		c.fail("BR-63", "BT-49", "buyer.electronicAddress.scheme", "Buyer electronic address has no scheme")
	}
	if !empty(inv.Payee) {
		c.require(required{"BR-17", "BT-59", "payee.name", "Payee name", inv.Payee.Name})
	}
	if r := inv.TaxRepresentative; !empty(r) {
		c.require(
			required{"BR-18", "BT-62", "taxRepresentative.name", "Seller tax representative name", r.Name},
			required{"BR-56", "BT-63", "taxRepresentative.vatId", "Seller tax representative VAT identifier", r.VATID},
		)
		c.require(required{"BR-20", "BT-69", "taxRepresentative.address.country", "Tax representative country code", r.Address.Country})
	}
	for _, v := range []struct{ id, term, path string }{
		{inv.Seller.VATID, "BT-31", "seller.vatId"}, {inv.TaxRepresentative.VATID, "BT-63", "taxRepresentative.vatId"},
		{inv.Buyer.VATID, "BT-48", "buyer.vatId"},
	} {
		if v.id != "" && !countryPrefix(v.id) {
			c.fail("BR-CO-09", v.term, v.path, "VAT identifier %q does not start with a country code", v.id)
		}
	}
}

// empty reports whether a party has no data at all.
func empty(p invoice.Party) bool {
	if len(p.IDs) == 0 {
		p.IDs = nil
	}
	return reflect.ValueOf(p).IsZero()
}

// countryPrefix reports whether a VAT identifier starts with two capital letters.
func countryPrefix(id string) bool {
	return len(id) > 2 && id[0] >= 'A' && id[0] <= 'Z' && id[1] >= 'A' && id[1] <= 'Z'
}

// payment checks the payment instructions (BR-49, BR-50, BR-61).
func (c *checker) payment() {
	p := c.inv.Payment
	used := p.MeansText != "" || p.IBAN != "" || len(p.Accounts) > 0 || p.Card != (invoice.Card{}) || p.DirectDebit != (invoice.Debit{})
	if used {
		c.require(required{"BR-49", "BT-81", "payment.meansCode", "Payment means type code", p.MeansCode})
	}
	for i, a := range p.Accounts {
		c.require(required{"BR-50", "BT-84", fmt.Sprintf("payment.accounts[%d].iban", i), "Payment account identifier", a.IBAN})
	}
	if (p.MeansCode == "30" || p.MeansCode == "58") && p.IBAN == "" {
		c.fail("BR-61", "BT-84", "payment.iban", "Payment means %s (credit transfer) needs a payment account", p.MeansCode)
	}
}
