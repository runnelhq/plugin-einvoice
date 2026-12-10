package rules

import (
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// validXRechnung is the valid invoice with what XRechnung needs in addition.
func validXRechnung() *invoice.Invoice {
	inv := valid()
	inv.BuyerReference = "04011000-12345-03"
	inv.Seller.Address.PostalCode, inv.Buyer.Address.PostalCode = "10115", "53111"
	inv.Seller.Contact = invoice.Contact{Name: "Buchhaltung", Phone: "+49 30 1234", Email: "re@muster.de"}
	inv.PaymentTerms = "Zahlbar in 30 Tagen.\n#SKONTO#TAGE=14#PROZENT=2.00#\n"
	return inv
}

func xr(inv *invoice.Invoice) []Message {
	return Check(inv, Options{Specification: "urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0", Profile: ProfileXRechnung})
}

func TestXRechnung(t *testing.T) {
	if msgs := xr(validXRechnung()); len(msgs) != 0 {
		t.Fatalf("messages: %+v", msgs)
	}
	if msgs := check(validXRechnung()); len(msgs) != 0 {
		t.Fatalf("EN 16931 alone: %+v", msgs)
	}
	tests := []struct {
		name     string
		mutate   func(inv *invoice.Invoice)
		rule     string
		severity string
	}{
		{"leitweg-id", func(i *invoice.Invoice) { i.BuyerReference = "" }, "BR-DE-15", Error},
		{"contact", func(i *invoice.Invoice) { i.Seller.Contact = invoice.Contact{} }, "BR-DE-2", Error},
		{"contact email", func(i *invoice.Invoice) { i.Seller.Contact.Email = "" }, "BR-DE-7", Error},
		{"bad email", func(i *invoice.Invoice) { i.Seller.Contact.Email = "re@muster" }, "BR-DE-28", Warning},
		{"bad phone", func(i *invoice.Invoice) { i.Seller.Contact.Phone = "12" }, "BR-DE-27", Warning},
		{"buyer post code", func(i *invoice.Invoice) { i.Buyer.Address.PostalCode = "" }, "BR-DE-9", Error},
		{"delivery city", func(i *invoice.Invoice) { i.Delivery.Address = invoice.Address{PostalCode: "1", Country: "DE"} }, "BR-DE-10", Error},
		{"type code", func(i *invoice.Invoice) { i.TypeCode = "393" }, "BR-DE-17", Warning},
		{"skonto", func(i *invoice.Invoice) { i.PaymentTerms = "#SKONTO#TAGE=14#PROZENT=2#" }, "BR-DE-18", Error},
		{"corrected invoice", func(i *invoice.Invoice) { i.TypeCode = "384" }, "BR-DE-26", Warning},
		{"no payment", func(i *invoice.Invoice) { i.Payment = invoice.Payment{} }, "BR-DE-1", Error},
		{"transfer without account", func(i *invoice.Invoice) { i.Payment.IBAN, i.Payment.Accounts = "", nil }, "BR-DE-23-a", Error},
		{"transfer with card", func(i *invoice.Invoice) { i.Payment.Card.Number = "1234" }, "BR-DE-23-b", Error},
		{"bad iban", func(i *invoice.Invoice) { i.Payment.Accounts[0].IBAN = "DE02120300000000202052" }, "BR-DE-19", Warning},
		{"card without card", func(i *invoice.Invoice) { i.Payment.MeansCode = "48" }, "BR-DE-24-a", Error},
		{"debit without creditor", func(i *invoice.Invoice) {
			i.Payment = invoice.Payment{MeansCode: "59", DirectDebit: invoice.Debit{MandateID: "M1", Account: "DE02120300000000202051"}}
		}, "BR-DE-30", Error},
		{"debit bad iban", func(i *invoice.Invoice) {
			i.Payment = invoice.Payment{MeansCode: "59", DirectDebit: invoice.Debit{CreditorID: "DE98ZZZ09999999999", Account: "DE00"}}
		}, "BR-DE-20", Warning},
		{"rate missing", func(i *invoice.Invoice) {
			i.Lines = i.Lines[:1]
			i.Lines[0].TaxCategory, i.Lines[0].TaxRate = "O", invoice.Amount{}
			i.AllowanceCharges = nil
			i.Seller.VATID, i.Seller.LegalID.Value = "", "HRB 1"
			i.Taxes = []invoice.Tax{{Category: "O", Base: a("200.00"), Amount: a("0"), ExemptionReason: "not subject"}}
			i.Totals = invoice.Totals{LineTotal: a("200.00"), Net: a("200.00"), Tax: a("0"), Gross: a("200.00"), Due: a("200.00")}
		}, "BR-DE-14", Error},
		{"no vat id", func(i *invoice.Invoice) { i.Seller.VATID, i.Seller.LegalID.Value = "", "HRB 1" }, "BR-DE-16", Error},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := validXRechnung()
			tt.mutate(inv)
			for _, m := range xr(inv) {
				if m.Rule == tt.rule {
					if m.Severity != tt.severity {
						t.Errorf("severity %s", m.Severity)
					}
					return
				}
			}
			t.Errorf("no %s: %+v", tt.rule, xr(inv))
		})
	}
}

func TestSubLines(t *testing.T) {
	inv := validXRechnung()
	inv.Lines[2].Amount = a("40.00")
	inv.Lines[2].TaxCategory = ""
	msgs := Check(inv, Options{Specification: "x", Profile: ProfileXRechnung, Extension: true})
	if len(msgs) != 2 || msgs[0].Rule != "BR-DEX-02" || msgs[0].Path != "lines[1].lineAmount" || msgs[1].Rule != "BR-DEX-03" {
		t.Errorf("messages: %+v", msgs)
	}
}

func TestProfiles(t *testing.T) {
	for _, p := range []string{ProfileMinimum, ProfileBasicWL} {
		msgs := Check(&invoice.Invoice{}, Options{Profile: p})
		if len(msgs) != 1 || msgs[0].Rule != "EINV-PROFILE" || msgs[0].Severity != Error || Valid(msgs) {
			t.Errorf("%s: %+v", p, msgs)
		}
	}
	msgs := Check(valid(), Options{Specification: "x", Profile: ProfileExtended})
	if len(msgs) != 1 || msgs[0].Rule != "EINV-PROFILE" || msgs[0].Severity != Warning || !Valid(msgs) {
		t.Errorf("EXTENDED: %+v", msgs)
	}
}
