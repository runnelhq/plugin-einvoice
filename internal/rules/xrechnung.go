package rules

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/iban"
	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// Profiles after einvoice.detect that change the check.
const (
	ProfileXRechnung = "XRECHNUNG"
	ProfileExtended  = "EXTENDED"
	ProfileMinimum   = "MINIMUM"
	ProfileBasicWL   = "BASICWL"
)

func (c *checker) warn(rule, term, path, format string, args ...any) {
	c.msgs = append(c.msgs, Message{Rule: rule, Severity: Warning, Term: term, Path: path, Text: fmt.Sprintf(format, args...)})
}

// profile reports profiles the check does not cover; it returns false if the rules of EN 16931
// do not apply at all.
func (c *checker) profile() bool {
	switch c.opt.Profile {
	case ProfileMinimum, ProfileBasicWL:
		c.fail("EINV-PROFILE", "BT-24", "format.profile", "Profile %s is no e-invoice after EN 16931, only an aid for booking; "+
			"the invoice needs another document", c.opt.Profile)
		return false
	case ProfileExtended:
		c.warn("EINV-PROFILE", "BT-24", "format.profile", "Profile EXTENDED is checked like EN 16931; its additional terms are not checked")
	}
	return true
}

var (
	skontoPattern = regexp.MustCompile(`^#SKONTO#TAGE=[0-9]+#PROZENT=[0-9]+\.[0-9]{2}(#BASISBETRAG=-?[0-9]+\.[0-9]{2})?#$`)
	phonePattern  = regexp.MustCompile(`([0-9].*){3,}`)
	emailPattern  = regexp.MustCompile(`^[^@\s]+@([^@.\s]+\.)+[^@.\s]+$`)
	// typeCodes are the invoice types XRechnung allows (BR-DE-17).
	typeCodes = []string{"326", "380", "384", "389", "381", "875", "876", "877"}
	// vatCategories need a VAT identifier or tax number of the seller (BR-DE-16).
	vatCategories = []string{"S", "Z", "E", "AE", "K", "G", "L", "M"}
)

// xrechnung checks the national rules of XRechnung (BR-DE-*) and of its extension (BR-DEX-*).
func (c *checker) xrechnung() {
	inv := c.inv
	s, b := inv.Seller, inv.Buyer
	c.require(
		required{"BR-DE-15", "BT-10", "buyerReference", "Buyer reference (Leitweg-ID)", inv.BuyerReference},
		required{"BR-DE-3", "BT-37", "seller.address.city", "Seller city", s.Address.City},
		required{"BR-DE-4", "BT-38", "seller.address.postalCode", "Seller post code", s.Address.PostalCode},
		required{"BR-DE-5", "BT-41", "seller.contact.name", "Seller contact point", s.Contact.Name},
		required{"BR-DE-6", "BT-42", "seller.contact.phone", "Seller contact telephone number", s.Contact.Phone},
		required{"BR-DE-7", "BT-43", "seller.contact.email", "Seller contact email address", s.Contact.Email},
		required{"BR-DE-8", "BT-52", "buyer.address.city", "Buyer city", b.Address.City},
		required{"BR-DE-9", "BT-53", "buyer.address.postalCode", "Buyer post code", b.Address.PostalCode},
	)
	if s.Contact == (invoice.Contact{}) {
		c.fail("BR-DE-2", "BG-6", "seller.contact", "Seller contact is missing")
	}
	if d := inv.Delivery.Address; d != (invoice.Address{}) {
		c.require(
			required{"BR-DE-10", "BT-77", "delivery.address.city", "Deliver to city", d.City},
			required{"BR-DE-11", "BT-78", "delivery.address.postalCode", "Deliver to post code", d.PostalCode},
		)
	}
	for i, x := range inv.Taxes {
		c.require(required{"BR-DE-14", "BT-119", fmt.Sprintf("taxes[%d].rate", i), "VAT category rate", x.Rate.Text})
	}
	if s.VATID == "" && s.TaxNumber == "" && inv.TaxRepresentative.VATID == "" && slices.ContainsFunc(c.items(), func(it item) bool {
		return slices.Contains(vatCategories, it.category)
	}) {
		c.fail("BR-DE-16", "BT-31", "seller.vatId", "The seller needs a VAT identifier or tax number, or the tax representative a VAT identifier")
	}
	if inv.TypeCode != "" && !slices.Contains(typeCodes, inv.TypeCode) {
		c.warn("BR-DE-17", "BT-3", "typeCode", "Invoice type code %s is not one of %s", inv.TypeCode, strings.Join(typeCodes, ", "))
	}
	for line := range strings.SplitSeq(inv.PaymentTerms, "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "#") && !skontoPattern.MatchString(line) {
			c.fail("BR-DE-18", "BT-20", "paymentTerms", "Cash discount %q does not follow #SKONTO#TAGE=n#PROZENT=n.nn#[BASISBETRAG=n.nn#]", line)
		}
	}
	if inv.TypeCode == "384" && len(inv.PrecedingInvoices) == 0 {
		c.warn("BR-DE-26", "BG-3", "precedingInvoices", "A corrected invoice (384) should name the preceding invoice")
	}
	if p := s.Contact.Phone; p != "" && !phonePattern.MatchString(p) {
		c.warn("BR-DE-27", "BT-42", "seller.contact.phone", "Telephone number %q should have at least three digits", p)
	}
	if e := s.Contact.Email; e != "" && !emailPattern.MatchString(e) {
		c.warn("BR-DE-28", "BT-43", "seller.contact.email", "E-mail address %q does not look valid", e)
	}
	c.xrechnungPayment()
	if c.opt.Extension {
		c.subLines()
	}
}

// xrechnungPayment checks the payment instructions of XRechnung (BR-DE-1, BR-DE-19 to BR-DE-25,
// BR-DE-30, BR-DE-31).
func (c *checker) xrechnungPayment() {
	p := c.inv.Payment
	if p.MeansCode == "" {
		c.fail("BR-DE-1", "BG-16", "payment", "Payment instructions are missing")
		return
	}
	transfer := len(p.Accounts) > 0 || p.IBAN != ""
	debit := p.DirectDebit != (invoice.Debit{})
	c.means(p.MeansCode, transfer, p.Card != (invoice.Card{}), debit)
	if p.MeansCode == "58" {
		for i, a := range p.Accounts {
			if _, err := iban.Parse(a.IBAN); a.IBAN != "" && err != nil {
				c.warn("BR-DE-19", "BT-84", fmt.Sprintf("payment.accounts[%d].iban", i), "%q is no valid IBAN: %v", a.IBAN, err)
			}
		}
	}
	if debit {
		d := p.DirectDebit
		c.require(
			required{"BR-DE-30", "BT-90", "payment.directDebit.creditorId", "Bank assigned creditor identifier", d.CreditorID},
			required{"BR-DE-31", "BT-91", "payment.directDebit.account", "Debited account identifier", d.Account},
		)
		if _, err := iban.Parse(d.Account); p.MeansCode == "59" && d.Account != "" && err != nil {
			c.warn("BR-DE-20", "BT-91", "payment.directDebit.account", "%q is no valid IBAN: %v", d.Account, err)
		}
	}
}

// means checks that the payment data fit the payment means (BR-DE-23 to BR-DE-25).
func (c *checker) means(code string, transfer, card, debit bool) {
	switch code {
	case "30", "58":
		if !transfer {
			c.fail("BR-DE-23-a", "BG-17", "payment.accounts", "Payment means %s (credit transfer) needs the account for the transfer", code)
		}
		if card || debit {
			c.fail("BR-DE-23-b", "BG-17", "payment", "Payment means %s (credit transfer) must not have card or direct debit data", code)
		}
	case "48", "54", "55":
		if !card {
			c.fail("BR-DE-24-a", "BG-18", "payment.card", "Payment means %s (card) needs the card data", code)
		}
		if transfer || debit {
			c.fail("BR-DE-24-b", "BG-18", "payment", "Payment means %s (card) must not have accounts or direct debit data", code)
		}
	case "59":
		if !debit {
			c.fail("BR-DE-25-a", "BG-19", "payment.directDebit", "Payment means 59 (direct debit) needs the direct debit data")
		}
		if transfer || card {
			c.fail("BR-DE-25-b", "BG-19", "payment", "Payment means 59 (direct debit) must not have accounts or card data")
		}
	}
}

// subLines checks the sub-lines of the extension of XRechnung: the net amount of a line
// should be the sum of its sub-lines (BR-DEX-02), every sub-line has a VAT category
// (BR-DEX-03).
func (c *checker) subLines() {
	sums := map[string]*sum{}
	for _, l := range c.inv.Lines {
		if l.ParentID != "" {
			if sums[l.ParentID] == nil {
				sums[l.ParentID] = &sum{}
			}
			sums[l.ParentID].add(l.Amount)
		}
	}
	for i, l := range c.inv.Lines {
		p := fmt.Sprintf("lines[%d].", i)
		if l.ParentID != "" && l.TaxCategory == "" {
			c.fail("BR-DEX-03", "BT-151", p+"taxCategory", "Sub-line %s has no VAT category", l.ID)
		}
		s, ok := sums[l.ID]
		if !ok || !s.ok {
			continue
		}
		if amount, ok := num(l.Amount); ok && amount.Cmp(s.total) != 0 {
			c.warn("BR-DEX-02", "BT-131", p+"lineAmount", "Net amount %s of line %s is not the sum %s of its sub-lines", l.Amount.Text, l.ID, show(s.total))
		}
	}
}

// sum adds amounts; ok is false once one is no number.
type sum struct {
	total *big.Rat
	ok    bool
}

func (s *sum) add(a invoice.Amount) {
	if s.total == nil {
		s.total, s.ok = new(big.Rat), true
	}
	r, ok := num(a)
	if !ok {
		s.ok = false
		return
	}
	s.total.Add(s.total, r)
}
