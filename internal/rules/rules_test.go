package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

var a = invoice.A

// valid is a small invoice that fulfils every rule: two lines at 19 % and 7 %, an allowance
// and a charge on document level.
func valid() *invoice.Invoice {
	return &invoice.Invoice{
		Number: "RE-1", Date: "2026-12-01", TypeCode: "380", Currency: "EUR", DueDate: "2026-12-31",
		Seller: invoice.Party{Name: "Muster GmbH", VATID: "DE123456789", Address: invoice.Address{City: "Berlin", Country: "DE"},
			ElectronicAddress: invoice.ID{Value: "re@muster.de", Scheme: "EM"}},
		Buyer:   invoice.Party{Name: "Kunde AG", Address: invoice.Address{City: "Bonn", Country: "DE"}},
		Payment: invoice.Payment{MeansCode: "58", IBAN: "DE02120300000000202051", Accounts: []invoice.Account{{IBAN: "DE02120300000000202051"}}},
		AllowanceCharges: []invoice.Allowance{
			{Amount: a("10.00"), TaxCategory: "S", TaxRate: a("19"), Reason: "Rabatt"},
			{Charge: true, Amount: a("5.00"), TaxCategory: "S", TaxRate: a("19"), ReasonCode: "FC"},
		},
		Lines: []invoice.Line{
			{ID: "1", Quantity: a("2"), Unit: "H87", Amount: a("200.00"), NetPrice: a("100"), TaxCategory: "S", TaxRate: a("19"), ItemName: "A"},
			{ID: "2", Quantity: a("1"), Unit: "H87", Amount: a("50.00"), NetPrice: a("50"), TaxCategory: "S", TaxRate: a("7"), ItemName: "B"},
			{ID: "2.1", ParentID: "2", Quantity: a("1"), Unit: "H87", Amount: a("50.00"), ItemName: "B1"},
		},
		Taxes: []invoice.Tax{
			{Category: "S", Rate: a("19"), Base: a("195.00"), Amount: a("37.05")},
			{Category: "S", Rate: a("7"), Base: a("50.00"), Amount: a("3.50")},
		},
		Totals: invoice.Totals{LineTotal: a("250.00"), AllowanceTotal: a("10.00"), ChargeTotal: a("5.00"), Net: a("245.00"),
			Tax: a("40.55"), Gross: a("285.55"), Due: a("285.55")},
	}
}

func check(inv *invoice.Invoice) []Message {
	return Check(inv, Options{Specification: "urn:cen.eu:en16931:2017"})
}

func TestValid(t *testing.T) {
	if msgs := check(valid()); len(msgs) != 0 {
		t.Fatalf("messages: %+v", msgs)
	}
	if !Valid(nil) || Valid([]Message{{Severity: Error}}) || !Valid([]Message{{Severity: Warning}}) {
		t.Error("Valid")
	}
}

// TestBroken breaks the valid invoice in one place and expects the rule (and only rules of
// the listed ones).
func TestBroken(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(inv *invoice.Invoice)
		want   []string // the first is the rule of the test, the others may follow
		path   string
	}{
		{"number", func(i *invoice.Invoice) { i.Number = "" }, []string{"BR-02"}, "number"},
		{"date", func(i *invoice.Invoice) { i.Date = "" }, []string{"BR-03"}, "date"},
		{"bad date", func(i *invoice.Invoice) { i.DueDate = "2026-02-30" }, []string{"EINV-DATE"}, "dueDate"},
		{"seller country", func(i *invoice.Invoice) { i.Seller.Address = invoice.Address{} }, []string{"BR-09"}, "seller.address.country"},
		{"buyer name", func(i *invoice.Invoice) { i.Buyer.Name = "" }, []string{"BR-07"}, "buyer.name"},
		{"no lines", func(i *invoice.Invoice) { i.Lines = nil }, []string{"BR-16", "BR-CO-10", "BR-S-08"}, "lines"},
		{"line quantity", func(i *invoice.Invoice) { i.Lines[0].Quantity = invoice.Amount{} }, []string{"BR-22"}, "lines[0].quantity"},
		{"line unit", func(i *invoice.Invoice) { i.Lines[1].Unit = "" }, []string{"BR-23"}, "lines[1].unit"},
		{"sub-line unit", func(i *invoice.Invoice) { i.Lines[2].Unit = "" }, nil, ""},
		{"negative price", func(i *invoice.Invoice) { i.Lines[0].NetPrice = a("-1") }, []string{"BR-27"}, "lines[0].netPrice"},
		{"decimal comma", func(i *invoice.Invoice) { i.Lines[0].Quantity = a("2,0") }, []string{"EINV-DECIMAL"}, "lines[0].quantity"},
		{"line period", func(i *invoice.Invoice) { i.Lines[0].Period = invoice.Period{Start: "2026-12-02", End: "2026-12-01"} }, []string{"BR-30"}, "lines[0].period.end"},
		{"allowance reason", func(i *invoice.Invoice) { i.AllowanceCharges[0].Reason = "" }, []string{"BR-33"}, "allowanceCharges[0].reason"},
		{"charge category", func(i *invoice.Invoice) { i.AllowanceCharges[1].TaxCategory = "" }, []string{"BR-37", "BR-S-08"}, "allowanceCharges[1].taxCategory"},
		{"line total", func(i *invoice.Invoice) { i.Totals.LineTotal = a("251.00") }, []string{"BR-CO-10", "BR-CO-13"}, "totals.lineTotal"},
		{"allowance total", func(i *invoice.Invoice) { i.Totals.AllowanceTotal = invoice.Amount{} }, []string{"BR-CO-11", "BR-CO-13"}, "totals.allowanceTotal"},
		{"net", func(i *invoice.Invoice) { i.Totals.Net = a("250.00") }, []string{"BR-CO-13", "BR-CO-15"}, "totals.net"},
		{"tax total", func(i *invoice.Invoice) { i.Totals.Tax = a("40.56") }, []string{"BR-CO-14", "BR-CO-15"}, "totals.tax"},
		{"gross", func(i *invoice.Invoice) { i.Totals.Gross = a("285.56") }, []string{"BR-CO-15", "BR-CO-16"}, "totals.gross"},
		{"due", func(i *invoice.Invoice) { i.Totals.Prepaid = a("100.00") }, []string{"BR-CO-16"}, "totals.due"},
		{"three decimals", func(i *invoice.Invoice) { i.Totals.Due = a("285.550") }, []string{"BR-DEC-18"}, "totals.due"},
		{"vat amount", func(i *invoice.Invoice) {
			i.Taxes[0].Amount = a("39.05")
			i.Totals.Tax = a("42.55")
			i.Totals.Gross = a("287.55")
			i.Totals.Due = a("287.55")
		}, []string{"BR-CO-17", "BR-S-09"}, "taxes[0].amount"},
		{"vat amount within 1", func(i *invoice.Invoice) {
			i.Taxes[0].Amount = a("37.06")
			i.Totals.Tax = a("40.56")
			i.Totals.Gross = a("285.56")
			i.Totals.Due = a("285.56")
		}, nil, ""},
		{"no breakdown", func(i *invoice.Invoice) { i.Taxes = nil }, []string{"BR-CO-18", "BR-S-01", "BR-CO-14"}, "taxes"},
		{"breakdown rate", func(i *invoice.Invoice) { i.Taxes[1].Rate = invoice.Amount{} }, []string{"BR-48", "BR-S-08"}, "taxes[1].rate"},
		{"taxable amount", func(i *invoice.Invoice) { i.Taxes[1].Base = a("60.00"); i.Taxes[1].Amount = a("4.20") }, []string{"BR-S-08", "BR-CO-14", "BR-CO-15"}, "taxes[1].base"},
		{"standard rate 0", func(i *invoice.Invoice) { i.Lines[1].TaxRate = a("0") }, []string{"BR-S-05", "BR-S-08", "BR-S-01"}, "lines[1].taxRate"},
		{"standard exemption", func(i *invoice.Invoice) { i.Taxes[0].ExemptionReason = "frei" }, []string{"BR-S-10"}, "taxes[0].exemptionReason"},
		{"no seller vat id", func(i *invoice.Invoice) { i.Seller.VATID = "" }, []string{"BR-CO-26", "BR-S-02", "BR-S-03", "BR-S-04"}, "seller"},
		{"vat id prefix", func(i *invoice.Invoice) { i.Seller.VATID = "123456789" }, []string{"BR-CO-09"}, "seller.vatId"},
		{"electronic address", func(i *invoice.Invoice) { i.Seller.ElectronicAddress.Scheme = "" }, []string{"BR-62"}, "seller.electronicAddress.scheme"},
		{"payee name", func(i *invoice.Invoice) { i.Payee.VATID = "DE1" }, []string{"BR-17"}, "payee.name"},
		{"credit transfer", func(i *invoice.Invoice) { i.Payment.IBAN, i.Payment.Accounts = "", nil }, []string{"BR-61"}, "payment.iban"},
		{"means code", func(i *invoice.Invoice) { i.Payment.MeansCode = "" }, []string{"BR-49"}, "payment.meansCode"},
		{"tax currency", func(i *invoice.Invoice) { i.TaxCurrency = "CHF" }, []string{"BR-53"}, "totals.taxInTaxCurrency"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := valid()
			tt.mutate(inv)
			msgs := check(inv)
			if len(tt.want) == 0 {
				if len(msgs) != 0 {
					t.Fatalf("messages: %+v", msgs)
				}
				return
			}
			found := false
			for _, m := range msgs {
				if !slices.Contains(tt.want, m.Rule) {
					t.Errorf("unexpected %+v", m)
				}
				if m.Rule == tt.want[0] && m.Path == tt.path {
					found = true
					if m.Severity != Error || m.Text == "" || !strings.HasPrefix(m.Term, "B") && m.Term != "" {
						t.Errorf("message %+v", m)
					}
				}
			}
			if !found {
				t.Errorf("no %s at %s: %+v", tt.want[0], tt.path, msgs)
			}
		})
	}
}

// TestCategories checks the rules of the VAT categories with an invoice of one category.
func TestCategories(t *testing.T) {
	one := func(cat, rate, reason string) *invoice.Invoice {
		inv := valid()
		inv.AllowanceCharges = nil
		inv.Lines = inv.Lines[:1]
		inv.Lines[0].TaxCategory, inv.Lines[0].TaxRate = cat, a(rate)
		inv.Taxes = []invoice.Tax{{Category: cat, Rate: a(rate), Base: a("200.00"), Amount: a("0"), ExemptionReason: reason}}
		inv.Totals = invoice.Totals{LineTotal: a("200.00"), Net: a("200.00"), Tax: a("0"), Gross: a("200.00"), Due: a("200.00")}
		return inv
	}
	tests := []struct {
		name string
		inv  *invoice.Invoice
		want string
	}{
		{"zero rated", one("Z", "0", ""), ""},
		{"zero rated with reason", one("Z", "0", "x"), "BR-Z-10"},
		{"zero rated with rate", one("Z", "7", ""), "BR-Z-05"},
		{"exempt", one("E", "0", "§ 4 UStG"), ""},
		{"exempt without reason", one("E", "0", ""), "BR-E-10"},
		{"reverse charge", func() *invoice.Invoice { i := one("AE", "0", "Reverse charge"); i.Buyer.VATID = "FR1"; return i }(), ""},
		{"reverse charge without buyer", one("AE", "0", "Reverse charge"), "BR-AE-02"},
		{"intra-community", func() *invoice.Invoice {
			i := one("K", "0", "Intra-community supply")
			i.Buyer.VATID, i.Delivery.Date, i.Delivery.Address.Country = "FR1", "2026-12-01", "FR"
			return i
		}(), ""},
		{"intra-community without delivery", func() *invoice.Invoice { i := one("K", "0", "x"); i.Buyer.VATID = "FR1"; return i }(), "BR-IC-11"},
		{"export", one("G", "0", "Export"), ""},
		{"not subject", func() *invoice.Invoice {
			i := one("O", "", "Not subject to VAT")
			i.Seller.VATID, i.Seller.TaxNumber = "", ""
			i.Seller.LegalID.Value = "HRB 1"
			return i
		}(), ""},
		{"not subject with vat id", func() *invoice.Invoice { i := one("O", "", "x"); i.Seller.VATID = "DE1"; return i }(), "BR-O-02"},
		{"exempt twice", func() *invoice.Invoice { i := one("E", "0", "x"); i.Taxes = append(i.Taxes, i.Taxes[0]); return i }(), "BR-E-01"},
		{"exempt with tax", func() *invoice.Invoice {
			i := one("E", "0", "x")
			i.Taxes[0].Amount, i.Totals.Tax, i.Totals.Gross, i.Totals.Due = a("1.00"), a("1.00"), a("201.00"), a("201.00")
			return i
		}(), "BR-E-09"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgs := check(tt.inv)
			if tt.want == "" {
				if len(msgs) != 0 {
					t.Fatalf("messages: %+v", msgs)
				}
				return
			}
			for _, m := range msgs {
				if m.Rule == tt.want {
					return
				}
			}
			t.Errorf("no %s: %+v", tt.want, msgs)
		})
	}
}

func TestExtension(t *testing.T) {
	inv := valid()
	inv.Totals.Due = a("300.00") // third party payments of the extension
	if msgs := Check(inv, Options{Specification: "x", Extension: true}); len(msgs) != 0 {
		t.Errorf("messages: %+v", msgs)
	}
	if msgs := Check(inv, Options{}); len(msgs) != 2 {
		t.Errorf("messages: %+v", msgs)
	}
}

func TestRound(t *testing.T) {
	for in, want := range map[string]string{"1.005": "1.01", "-1.005": "-1.00", "2.344": "2.34", "-2.346": "-2.35", "7": "7.00"} {
		r, _ := num(a(in))
		if got := show(round2(r)); got != want {
			t.Errorf("round2(%s) = %s, want %s", in, got, want)
		}
	}
}
