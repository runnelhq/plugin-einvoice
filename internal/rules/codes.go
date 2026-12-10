package rules

import (
	"fmt"
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/codelist"
	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// code reports a code that is not in its list; empty codes are left to the rules on required
// terms.
func (c *checker) code(rule, term, path, what string, list *codelist.List, code string) {
	if code != "" && !list.Has(code) && !c.extraCode(list, code) {
		c.fail(rule, term, path, "%s %q is not in the code list", what, code)
	}
}

// extraCode allows the codes XRechnung adds: the schemes of digital health applications
// (XR01 to XR03) in the extension (BR-DEX-04 to BR-DEX-08), and the classification CVD
// (BR-TMP-CVD-01).
func (c *checker) extraCode(list *codelist.List, code string) bool {
	if c.opt.Profile != ProfileXRechnung {
		return false
	}
	switch list {
	case codelist.ItemClassification:
		return code == "CVD"
	case codelist.ICD, codelist.PartyIDScheme, codelist.EAS:
		return c.opt.Extension && (code == "XR01" || code == "XR02" || code == "XR03")
	}
	return false
}

// codes checks the codes of the invoice against the code lists of EN 16931 (BR-CL-*).
func (c *checker) codes() {
	inv := c.inv
	c.code("BR-CL-01", "BT-3", "typeCode", "Invoice type code", codelist.TypeCode, inv.TypeCode)
	c.code("BR-CL-04", "BT-5", "currency", "Invoice currency code", codelist.Currency, inv.Currency)
	c.code("BR-CL-05", "BT-6", "taxCurrency", "VAT accounting currency code", codelist.Currency, inv.TaxCurrency)
	c.code("BR-CL-16", "BT-81", "payment.meansCode", "Payment means code", codelist.PaymentMeans, inv.Payment.MeansCode)
	for _, p := range []struct {
		path  string
		party invoice.Party
	}{{"seller", inv.Seller}, {"buyer", inv.Buyer}, {"payee", inv.Payee}, {"taxRepresentative", inv.TaxRepresentative}} {
		c.partyCodes(p.path, p.party)
	}
	c.code("BR-CL-14", "BT-80", "delivery.address.country", "Country code", codelist.Country, inv.Delivery.Address.Country)
	c.code("BR-CL-26", "BT-71", "delivery.locationId.scheme", "Scheme of the delivery location", codelist.ICD, inv.Delivery.LocationID.Scheme)
	c.allowanceCodes(inv.AllowanceCharges, "allowanceCharges", true)
	for i, x := range inv.Taxes {
		p := fmt.Sprintf("taxes[%d].", i)
		c.code("BR-CL-17", "BT-118", p+"category", "VAT category code", codelist.TaxCategory, x.Category)
		c.code("BR-CL-22", "BT-121", p+"exemptionCode", "VAT exemption reason code", codelist.VATEX, strings.ToUpper(x.ExemptionCode))
	}
	for i, l := range inv.Lines {
		p := fmt.Sprintf("lines[%d].", i)
		c.code("BR-CL-18", "BT-151", p+"taxCategory", "VAT category code", codelist.TaxCategory, l.TaxCategory)
		c.code("BR-CL-23", "BT-130", p+"unit", "Unit of measure", codelist.Unit, l.Unit)
		c.code("BR-CL-23", "BT-150", p+"baseUnit", "Unit of measure", codelist.Unit, l.BaseUnit)
		c.code("BR-CL-15", "BT-159", p+"originCountry", "Country code", codelist.Country, l.OriginCountry)
		c.code("BR-CL-21", "BT-157", p+"standardId.scheme", "Scheme of the item standard identifier", codelist.ICD, l.StandardID.Scheme)
		for j, id := range l.Classifications {
			c.code("BR-CL-13", "BT-158", fmt.Sprintf("%sclassifications[%d].scheme", p, j), "Scheme of the item classification", codelist.ItemClassification, id.Scheme)
		}
		c.allowanceCodes(l.AllowanceCharges, p+"allowanceCharges", false)
	}
}

func (c *checker) partyCodes(path string, p invoice.Party) {
	c.code("BR-CL-14", "BT-40", path+".address.country", "Country code", codelist.Country, p.Address.Country)
	c.code("BR-CL-11", "BT-30", path+".legalId.scheme", "Scheme of the legal registration identifier", codelist.ICD, p.LegalID.Scheme)
	c.code("BR-CL-25", "BT-34", path+".electronicAddress.scheme", "Scheme of the electronic address", codelist.EAS, p.ElectronicAddress.Scheme)
	for i, id := range p.IDs {
		c.code("BR-CL-10", "BT-29", fmt.Sprintf("%s.ids[%d].scheme", path, i), "Scheme of the identifier", codelist.PartyIDScheme, id.Scheme)
	}
}

// allowanceCodes checks the VAT categories (document level only) and the reason codes of
// allowances and charges.
func (c *checker) allowanceCodes(list []invoice.Allowance, path string, document bool) {
	for i, a := range list {
		p := fmt.Sprintf("%s[%d].", path, i)
		if document {
			c.code("BR-CL-17", "BT-95", p+"taxCategory", "VAT category code", codelist.TaxCategory, a.TaxCategory)
		}
		if a.Charge {
			c.code("BR-CL-20", "BT-105", p+"reasonCode", "Charge reason code", codelist.ChargeReason, a.ReasonCode)
		} else {
			c.code("BR-CL-19", "BT-98", p+"reasonCode", "Allowance reason code", codelist.AllowanceReason, a.ReasonCode)
		}
	}
}
