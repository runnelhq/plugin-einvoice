package rules

import (
	"fmt"
	"math/big"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// Rate rules of a VAT category.
const (
	ratePositive = iota // greater than 0
	rateZero            // 0
	rateAny             // 0 or greater
	rateNone            // no rate
)

// Rules on the parties of a VAT category.
const (
	sellerVAT     = iota // seller VAT ID, tax number or VAT ID of the tax representative
	sellerVATOnly        // seller VAT ID or VAT ID of the tax representative
	buyerToo             // as sellerVAT, and the VAT ID or legal ID of the buyer
	buyerVAT             // as sellerVATOnly, and the VAT ID of the buyer
	noVATIDs             // no VAT ID of seller, tax representative or buyer
)

// category describes the rules of EN 16931 for a VAT category code (UNTDID 5305); the rules
// are numbered alike: 01 breakdown, 02 to 04 parties, 05 to 07 rates, 08 taxable amount,
// 09 tax amount, 10 exemption reason.
type category struct {
	code, prefix, name string
	rate               int
	perRate            bool // one breakdown per rate, with the tolerance of 1 for amounts
	parties            int
	exemption          bool // the breakdown needs (true) or must not have (false) an exemption reason
}

var categories = []category{
	{"S", "BR-S", "Standard rated", ratePositive, true, sellerVAT, false},
	{"Z", "BR-Z", "Zero rated", rateZero, false, sellerVAT, false},
	{"E", "BR-E", "Exempt from VAT", rateZero, false, sellerVAT, true},
	{"AE", "BR-AE", "Reverse charge", rateZero, false, buyerToo, true},
	{"K", "BR-IC", "Intra-community supply", rateZero, false, buyerVAT, true},
	{"G", "BR-G", "Export outside the EU", rateZero, false, sellerVATOnly, true},
	{"O", "BR-O", "Not subject to VAT", rateNone, false, noVATIDs, true},
	{"L", "BR-IG", "IGIC (Canary Islands)", rateAny, true, sellerVAT, false},
	{"M", "BR-IP", "IPSI (Ceuta and Melilla)", rateAny, true, sellerVAT, false},
}

// vat checks the rules of every VAT category used in the invoice.
func (c *checker) vat() {
	for _, k := range categories {
		c.category(k)
	}
	c.notSubject()
	c.intraCommunity()
}

// item is a line, allowance or charge with a VAT category.
type item struct {
	path, category string
	rate, amount   invoice.Amount
	sign           int // +1 line or charge, -1 allowance
	kind           int // 0 line, 1 allowance, 2 charge: the rules 02/05, 03/06, 04/07
}

func (c *checker) items() []item {
	var out []item
	for i, l := range c.inv.Lines {
		if l.ParentID == "" {
			out = append(out, item{fmt.Sprintf("lines[%d]", i), l.TaxCategory, l.TaxRate, l.Amount, 1, 0})
		}
	}
	for i, a := range c.inv.AllowanceCharges {
		it := item{fmt.Sprintf("allowanceCharges[%d]", i), a.TaxCategory, a.TaxRate, a.Amount, -1, 1}
		if a.Charge {
			it.sign, it.kind = 1, 2
		}
		out = append(out, it)
	}
	return out
}

var rateTerms = [3]string{"BT-152", "BT-96", "BT-103"}

func (c *checker) category(k category) {
	var used []item
	for _, it := range c.items() {
		if it.category == k.code {
			used = append(used, it)
		}
	}
	var breakdown []int
	for i, x := range c.inv.Taxes {
		if x.Category == k.code {
			breakdown = append(breakdown, i)
		}
	}
	if len(used) == 0 && len(breakdown) == 0 {
		return
	}
	switch {
	case len(used) > 0 && len(breakdown) == 0:
		c.fail(k.prefix+"-01", "BG-23", "taxes", "Category %s (%s) is used, but the VAT breakdown has no entry for it", k.code, k.name)
	case len(used) == 0 && k.perRate:
		c.fail(k.prefix+"-01", "BG-23", "taxes", "The VAT breakdown has category %s (%s), but no line, allowance or charge uses it", k.code, k.name)
	case len(used) > 0 && !k.perRate && len(breakdown) > 1:
		c.fail(k.prefix+"-01", "BG-23", "taxes", "The VAT breakdown has %d entries for category %s, it may have one", len(breakdown), k.code)
	}
	reported := map[int]bool{}
	for _, it := range used {
		if !reported[it.kind] && !c.partiesFit(k.parties) {
			reported[it.kind] = true
			c.fail(fmt.Sprintf("%s-%02d", k.prefix, 2+it.kind), "BT-31", "seller.vatId", "%s", partiesText(k))
		}
		c.rate(k, it)
	}
	for _, i := range breakdown {
		c.breakdown(k, i, used)
	}
}

// partiesFit checks the VAT identifiers a category needs.
func (c *checker) partiesFit(rule int) bool {
	s, r, b := c.inv.Seller, c.inv.TaxRepresentative, c.inv.Buyer
	seller := s.VATID != "" || s.TaxNumber != "" || r.VATID != ""
	sellerOnly := s.VATID != "" || r.VATID != ""
	switch rule {
	case sellerVATOnly:
		return sellerOnly
	case buyerToo:
		return seller && (b.VATID != "" || b.LegalID.Value != "")
	case buyerVAT:
		return sellerOnly && b.VATID != ""
	case noVATIDs:
		return s.VATID == "" && r.VATID == "" && b.VATID == ""
	}
	return seller
}

func partiesText(k category) string {
	switch k.parties {
	case sellerVATOnly:
		return "Category " + k.code + " needs the VAT identifier of the seller or of the tax representative"
	case buyerToo:
		return "Category " + k.code + " needs a VAT identifier or tax number of the seller and the VAT identifier or legal registration identifier of the buyer"
	case buyerVAT:
		return "Category " + k.code + " needs the VAT identifiers of the seller (or tax representative) and of the buyer"
	case noVATIDs:
		return "Category " + k.code + " must not have VAT identifiers of seller, tax representative or buyer"
	}
	return "Category " + k.code + " needs a VAT identifier or tax number of the seller or the VAT identifier of the tax representative"
}

// rate checks the VAT rate of a line, allowance or charge (rules 05 to 07).
func (c *checker) rate(k category, it item) {
	rule, term, path := fmt.Sprintf("%s-%02d", k.prefix, 5+it.kind), rateTerms[it.kind], it.path+".taxRate"
	if k.rate == rateNone {
		if it.rate.Text != "" {
			c.fail(rule, term, path, "Category %s must not have a VAT rate", k.code)
		}
		return
	}
	r, ok := num(it.rate)
	if !ok {
		return
	}
	switch {
	case k.rate == ratePositive && r.Sign() <= 0:
		c.fail(rule, term, path, "VAT rate %s of category %s must be greater than 0", it.rate.Text, k.code)
	case k.rate == rateZero && r.Sign() != 0:
		c.fail(rule, term, path, "VAT rate %s of category %s must be 0", it.rate.Text, k.code)
	case k.rate == rateAny && r.Sign() < 0:
		c.fail(rule, term, path, "VAT rate %s of category %s must not be negative", it.rate.Text, k.code)
	}
}

// breakdown checks an entry of the VAT breakdown (rules 08 to 10).
func (c *checker) breakdown(k category, i int, used []item) {
	x := c.inv.Taxes[i]
	p := fmt.Sprintf("taxes[%d].", i)
	rate, rateOK := num(x.Rate)
	sum := new(big.Rat)
	for _, it := range used {
		if k.perRate {
			r, ok := num(it.rate)
			if !ok || !rateOK || r.Cmp(rate) != 0 {
				continue
			}
		}
		v := numOr0(it.amount)
		if it.sign < 0 {
			v = neg(v)
		}
		sum.Add(sum, v)
	}
	if base, ok := num(x.Base); ok && (k.perRate && !near(base, sum) || !k.perRate && base.Cmp(sum) != 0) {
		c.fail(k.prefix+"-08", "BT-116", p+"base", "Taxable amount %s of category %s does not match lines + charges - allowances = %s", x.Base.Text, k.code, show(sum))
	}
	if k.perRate {
		c.taxAmount(k.prefix+"-09", i, x)
	} else if amount, ok := num(x.Amount); ok && amount.Sign() != 0 {
		c.fail(k.prefix+"-09", "BT-117", p+"amount", "VAT amount %s of category %s must be 0", x.Amount.Text, k.code)
	}
	hasReason := x.ExemptionReason != "" || x.ExemptionCode != ""
	switch {
	case k.exemption && !hasReason:
		c.fail(k.prefix+"-10", "BT-120", p+"exemptionReason", "Category %s needs a VAT exemption reason or reason code", k.code)
	case !k.exemption && hasReason:
		c.fail(k.prefix+"-10", "BT-120", p+"exemptionReason", "Category %s must not have a VAT exemption reason", k.code)
	}
}

// notSubject checks that an invoice not subject to VAT has no other category (BR-O-11 to
// BR-O-14).
func (c *checker) notSubject() {
	hasO := false
	for _, x := range c.inv.Taxes {
		hasO = hasO || x.Category == "O"
	}
	if !hasO {
		return
	}
	if len(c.inv.Taxes) > 1 {
		c.fail("BR-O-11", "BG-23", "taxes", "With category O (not subject to VAT) the VAT breakdown must have no other entry")
	}
	rules := [3]string{"BR-O-12", "BR-O-13", "BR-O-14"}
	for _, it := range c.items() {
		if it.category != "O" && it.category != "" {
			c.fail(rules[it.kind], "BT-151", it.path+".taxCategory", "With category O (not subject to VAT) no other category %s may be used", it.category)
		}
	}
}

// intraCommunity checks the delivery of an intra-community supply (BR-IC-11, BR-IC-12).
func (c *checker) intraCommunity() {
	for _, x := range c.inv.Taxes {
		if x.Category != "K" {
			continue
		}
		d := c.inv.Delivery
		if d.Date == "" && c.inv.Period == (invoice.Period{}) {
			c.fail("BR-IC-11", "BT-72", "delivery.date", "An intra-community supply needs the delivery date or the invoicing period")
		}
		if d.Address.Country == "" {
			c.fail("BR-IC-12", "BT-80", "delivery.address.country", "An intra-community supply needs the country of delivery")
		}
		return
	}
}
