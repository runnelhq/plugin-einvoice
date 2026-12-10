package codelist

import "testing"

func TestLists(t *testing.T) {
	for _, tt := range []struct {
		list    *List
		in, out string
		atLeast int
	}{
		{TypeCode, "380", "999", 50}, {Currency, "EUR", "EURO", 150}, {Country, "DE", "XX", 240},
		{PaymentMeans, "58", "999", 50}, {TaxCategory, "AE", "X", 10}, {AllowanceReason, "95", "AA", 15},
		{ChargeReason, "FC", "95", 100}, {PartyIDScheme, "SEPA", "XR01", 200}, {ICD, "0088", "SEPA", 200},
		{ItemClassification, "STI", "CVD", 100}, {VATEX, "VATEX-EU-AE", "VATEX", 50}, {Unit, "H87", "PIECE", 2000},
		{EAS, "EM", "0001", 50},
	} {
		if !tt.list.Has(tt.in) || !tt.list.Has(" "+tt.in+" ") || tt.list.Has(tt.out) || tt.list.Has("") || tt.list.Len() < tt.atLeast {
			t.Errorf("list with %s: Has(%s) %v, Has(%s) %v, Len %d", tt.in, tt.in, tt.list.Has(tt.in), tt.out, tt.list.Has(tt.out), tt.list.Len())
		}
	}
	if Release == "" {
		t.Error("no release")
	}
}
