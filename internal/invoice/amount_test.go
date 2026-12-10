package invoice

import (
	"encoding/json"
	"testing"
)

func TestAmountJSON(t *testing.T) {
	tests := []struct{ text, asText, asNumber string }{
		{"1190.00", `"1190.00"`, `1190.00`},
		{" -5.5 ", `"-5.5"`, `-5.5`},
		{"+.5", `"+.5"`, `0.5`},
		{"-.5", `"-.5"`, `-0.5`},
		{"7.", `"7."`, `7`},
		{"", `""`, `null`},
		{"1,5", `"1,5"`, `"1,5"`},
		{"1e3", `"1e3"`, `"1e3"`},
	}
	for _, tt := range tests {
		a := A(tt.text)
		if b, _ := json.Marshal(a); string(b) != tt.asText {
			t.Errorf("%q as text: %s", tt.text, b)
		}
		a.AsNumber = true
		if b, _ := json.Marshal(a); string(b) != tt.asNumber {
			t.Errorf("%q as number: %s", tt.text, b)
		}
	}
}

func TestPrepareOutput(t *testing.T) {
	inv := &Invoice{Taxes: []Tax{{Rate: A("19")}}}
	PrepareOutput(inv, true)
	if inv.Notes == nil || inv.Seller.IDs == nil || !inv.Taxes[0].Rate.AsNumber || !inv.Totals.Due.AsNumber {
		t.Errorf("%+v", inv)
	}
}

func TestDiscounts(t *testing.T) {
	d := Discounts("#SKONTO#TAGE=14#PROZENT=2.25#BASISBETRAG=-100.00#\nText\n#SKONTO#TAGE=30#PROZENT=1#")
	if len(d) != 2 || d[0].Days != "14" || d[0].Percent.Text != "2.25" || d[0].Base.Text != "-100.00" || d[1].Base.Text != "" {
		t.Errorf("%+v", d)
	}
}

func TestDate(t *testing.T) {
	for in, want := range map[string]string{"20261201": "2026-12-01", "2026-12-01": "2026-12-01", " 1201 ": "1201"} {
		if got := Date(in); got != want {
			t.Errorf("Date(%q) = %q", in, got)
		}
	}
}
