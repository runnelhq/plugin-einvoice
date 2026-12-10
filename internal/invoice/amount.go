package invoice

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
)

// Amount is an amount, a quantity or a percentage as written in the invoice (e.g. 1190.00).
// It is written to JSON as text, or as number (see PrepareOutput).
type Amount struct {
	Text     string
	AsNumber bool // write as JSON number
}

// A makes an Amount of a text; spaces around it are removed.
func A(s string) Amount { return Amount{Text: strings.TrimSpace(s)} }

var decimalPattern = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)$`)

// Valid reports whether the amount is a decimal number with a point, as EN 16931 requires.
func (a Amount) Valid() bool { return decimalPattern.MatchString(a.Text) }

// MarshalJSON writes the amount as text, or with AsNumber as number; an empty amount is
// "" or null, an amount that is no number stays text.
func (a Amount) MarshalJSON() ([]byte, error) {
	if !a.AsNumber {
		return json.Marshal(a.Text)
	}
	if a.Text == "" {
		return []byte("null"), nil
	}
	if !a.Valid() {
		return json.Marshal(a.Text)
	}
	t := strings.TrimPrefix(a.Text, "+")
	switch {
	case strings.HasPrefix(t, "."):
		t = "0" + t
	case strings.HasPrefix(t, "-."):
		t = "-0" + t[1:]
	}
	return []byte(strings.TrimSuffix(t, ".")), nil
}

var amountType = reflect.TypeFor[Amount]()

// PrepareOutput readies v (a pointer to a struct) for JSON: lists that are nil become
// empty lists, and with numbers every Amount writes itself as JSON number.
func PrepareOutput(v any, numbers bool) { prepare(reflect.ValueOf(v), numbers) }

func prepare(v reflect.Value, numbers bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			prepare(v.Elem(), numbers)
		}
	case reflect.Struct:
		if v.Type() == amountType {
			v.FieldByName("AsNumber").SetBool(numbers)
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				prepare(v.Field(i), numbers)
			}
		}
	case reflect.Slice:
		if v.IsNil() && v.CanSet() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
		for i := range v.Len() {
			prepare(v.Index(i), numbers)
		}
	default:
	}
}

var discountPattern = regexp.MustCompile(`#SKONTO#TAGE=(\d+)#PROZENT=(\d+(?:\.\d+)?)#(?:BASISBETRAG=(-?\d+(?:\.\d+)?)#)?`)

// Discounts reads the cash discounts (Skonto) in the payment terms after XRechnung.
func Discounts(terms string) []Discount {
	var out []Discount
	for _, m := range discountPattern.FindAllStringSubmatch(terms, -1) {
		out = append(out, Discount{Days: m[1], Percent: A(m[2]), Base: A(m[3])})
	}
	return out
}

// Date converts a date to YYYY-MM-DD: CII writes dates with format 102 as YYYYMMDD. Other
// texts stay as written.
func Date(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 8 && strings.Trim(s, "0123456789") == "" {
		return s[:4] + "-" + s[4:6] + "-" + s[6:]
	}
	return s
}
