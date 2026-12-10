package xmlsafe

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func readAll(data string, lim Limits) error {
	b, err := Prepare([]byte(data), lim)
	if err != nil {
		return err
	}
	d := NewDecoder(b, lim)
	for {
		if _, err := d.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func TestLimits(t *testing.T) {
	lim := Limits{MaxSize: 1000, MaxDepth: 3, MaxElements: 4, MaxText: 10}
	tests := []struct{ doc, err string }{
		{"<a><b><c/></b></a>", ""},
		{"\xef\xbb\xbf <a/>", ""},
		{"<a><!-- comment --><?pi x?></a>", ""},
		{"<a><b><c><d/></c></b></a>", "deeper than 3 levels"},
		{"<a><b/><b/><b/><b/></a>", "more than 4 elements"},
		{"<a>12345678901</a>", "longer than 10 bytes"},
		{"<a>" + strings.Repeat(" ", 1000) + "</a>", "larger than 1000 bytes"},
		{"  ", "empty"},
		{"<a>&unknown;</a>", "not well-formed"},
		{`<!ELEMENT a ANY><a/>`, "declaration"},
	}
	for _, tt := range tests {
		err := readAll(tt.doc, lim)
		if tt.err == "" && err != nil || tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
			t.Errorf("%.30q: err = %v, want %q", tt.doc, err, tt.err)
		}
	}
}

func TestReadAll(t *testing.T) {
	if _, err := ReadAll(strings.NewReader("12345"), 4); err == nil || !strings.Contains(err.Error(), "larger than 4 bytes") {
		t.Errorf("err = %v", err)
	}
	if b, err := ReadAll(strings.NewReader("1234"), 4); err != nil || string(b) != "1234" {
		t.Errorf("%q, %v", b, err)
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{10 << 20: "10 MiB", 2048: "2 KiB", 1000: "1000 bytes"} {
		if got := Size(n); got != want {
			t.Errorf("Size(%d) = %q", n, got)
		}
	}
}
