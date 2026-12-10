package xmltree

import (
	"strings"
	"testing"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
)

func TestPaths(t *testing.T) {
	doc := `<r xmlns="urn:r" xmlns:a="urn:a">
  <a:x id="1"> one </a:x>
  <a:x id="2"><a:t>B</a:t><a:v>two</a:v></a:x>
  <a:x id="3"><a:t>C</a:t><a:v>three</a:v></a:x>
  <a:y><a:s><a:k>VAT</a:k></a:s><a:c>DE1</a:c></a:y>
  <a:y><a:s><a:k>FC</a:k></a:s><a:c>123/456</a:c></a:y>
</r>`
	data, err := xmlsafe.Prepare([]byte(doc), xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	root, err := Parse(data, xmlsafe.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	p := Paths{Namespaces: map[string]string{"a": "urn:a"}}
	tests := map[string]string{
		"a:x":             "one",
		"a:x/@id":         "1",
		"a:x[@id=2]/a:v":  "two",
		"a:x[a:t=C]/a:v":  "three",
		"a:x[a:t!=B]/a:v": "three",
		"a:x[@id=9]/a:v":  "",
		"a:y":             "",
		"a:x[a:t=C]/@id":  "3",
		"a:x/a:v":         "two",
		"x":               "",
	}
	for path, want := range tests {
		if got := p.Value(root, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	if got := strings.Join(p.Values(root, "a:x/a:v"), ","); got != "two,three" {
		t.Errorf("Values = %s", got)
	}
	if p.First(nil, "a:x") != nil || p.Value(nil, "a:x") != "" {
		t.Error("nil node")
	}
}
