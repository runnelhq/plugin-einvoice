package rules

import (
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

func TestCodes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(inv *invoice.Invoice)
		rule   string
		path   string
	}{
		{"type code", func(i *invoice.Invoice) { i.TypeCode = "999" }, "BR-CL-01", "typeCode"},
		{"currency", func(i *invoice.Invoice) { i.Currency = "EURO" }, "BR-CL-04", "currency"},
		{"tax currency", func(i *invoice.Invoice) { i.TaxCurrency, i.Totals.TaxInTaxCurrency = "XYZ", a("1.00") }, "BR-CL-05", "taxCurrency"},
		{"country", func(i *invoice.Invoice) { i.Buyer.Address.Country = "XX" }, "BR-CL-14", "buyer.address.country"},
		{"origin", func(i *invoice.Invoice) { i.Lines[0].OriginCountry = "Germany" }, "BR-CL-15", "lines[0].originCountry"},
		{"payment means", func(i *invoice.Invoice) { i.Payment.MeansCode = "999" }, "BR-CL-16", "payment.meansCode"},
		{"line category", func(i *invoice.Invoice) { i.Lines[2].TaxCategory = "X" }, "BR-CL-18", "lines[2].taxCategory"},
		{"allowance reason", func(i *invoice.Invoice) { i.AllowanceCharges[0].ReasonCode = "FC" }, "BR-CL-19", "allowanceCharges[0].reasonCode"},
		{"charge reason", func(i *invoice.Invoice) { i.AllowanceCharges[1].ReasonCode = "95" }, "BR-CL-20", "allowanceCharges[1].reasonCode"},
		{"unit", func(i *invoice.Invoice) { i.Lines[0].Unit = "PIECE" }, "BR-CL-23", "lines[0].unit"},
		{"vatex", func(i *invoice.Invoice) { i.Taxes[0].ExemptionCode = "VATEX-XX" }, "BR-CL-22", "taxes[0].exemptionCode"},
		{"electronic address", func(i *invoice.Invoice) { i.Seller.ElectronicAddress.Scheme = "MAIL" }, "BR-CL-25", "seller.electronicAddress.scheme"},
		{"party id", func(i *invoice.Invoice) { i.Buyer.IDs = []invoice.ID{{Value: "1", Scheme: "XR01"}} }, "BR-CL-10", "buyer.ids[0].scheme"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := valid()
			tt.mutate(inv)
			msgs := check(inv)
			for _, m := range msgs {
				if m.Rule == tt.rule && m.Path == tt.path {
					return
				}
			}
			t.Errorf("no %s at %s: %+v", tt.rule, tt.path, msgs)
		})
	}
	// lower-case VATEX codes are fine; XRechnung allows XR01 in the extension and CVD.
	inv := valid()
	inv.Taxes[0].ExemptionCode = "vatex-eu-ae"
	inv.Buyer.IDs = []invoice.ID{{Value: "1", Scheme: "XR01"}}
	inv.Lines[0].Classifications = []invoice.ID{{Value: "M1", Scheme: "CVD"}}
	for _, m := range Check(inv, Options{Specification: "x", Profile: ProfileXRechnung, Extension: true}) {
		if m.Rule[:5] == "BR-CL" {
			t.Errorf("unexpected %+v", m)
		}
	}
}
