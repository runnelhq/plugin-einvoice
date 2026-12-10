// Package xmlsafe reads untrusted XML within limits. E-invoices come from outside: the
// decoder refuses document type declarations (no entities, no XXE, nothing loaded), other
// encodings than UTF-8, and documents that are too large, too deep, have too many elements
// or too long texts. encoding/xml itself never loads external entities or schemas.
package xmlsafe

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Limits bound what a document may contain.
type Limits struct {
	MaxSize     int64 // bytes of the document
	MaxDepth    int   // nesting of elements
	MaxElements int   // elements in the document
	MaxText     int   // bytes of one text between tags (e.g. an embedded attachment as Base64)
}

// Default limits: invoices are a few KB; embedded attachments (BG-24) make them larger.
const (
	DefaultMaxSize = 10 << 20 // 10 MiB
	MaxMaxSize     = 100 << 20
)

// DefaultLimits are the limits unless a configuration says otherwise.
var DefaultLimits = Limits{MaxSize: DefaultMaxSize, MaxDepth: 64, MaxElements: 1_000_000, MaxText: DefaultMaxSize}

// ErrPDF is returned for a PDF instead of XML.
var ErrPDF = errors.New("the document is a PDF, not XML; for ZUGFeRD/Factur-X take the XML out of the PDF first (e.g. with pdf.attachments)")

// ReadAll reads a whole document from r, at most limit bytes.
func ReadAll(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("the document is larger than %s (maxSize)", Size(limit))
	}
	return data, nil
}

// Size writes a number of bytes for messages, e.g. 10 MiB.
func Size(n int64) string {
	switch {
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MiB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KiB", n>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// Prepare checks the start of a document and removes a UTF-8 byte order mark. It
// recognizes PDFs and UTF-16 to give a clear message.
func Prepare(data []byte, lim Limits) ([]byte, error) {
	if int64(len(data)) > lim.MaxSize {
		return nil, fmt.Errorf("the document is larger than %s (maxSize)", Size(lim.MaxSize))
	}
	data = bytes.TrimPrefix(data, bomUTF8)
	start := bytes.TrimLeft(data, " \t\r\n")
	switch {
	case len(start) == 0:
		return nil, errors.New("the document is empty")
	case bytes.HasPrefix(start, []byte("%PDF-")):
		return nil, ErrPDF
	case bytes.HasPrefix(data, bomUTF16LE), bytes.HasPrefix(data, bomUTF16BE),
		len(data) > 1 && (data[0] == 0 || data[1] == 0):
		return nil, errors.New("the document is encoded in UTF-16; e-invoices use UTF-8")
	case start[0] != '<':
		return nil, errors.New("the document is not XML")
	}
	return data, nil
}

// Decoder reads the tokens of a document within limits.
type Decoder struct {
	d        *xml.Decoder
	lim      Limits
	depth    int
	elements int
}

// NewDecoder returns a decoder for a document checked with Prepare.
func NewDecoder(data []byte, lim Limits) *Decoder {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = true
	d.CharsetReader = func(charset string, _ io.Reader) (io.Reader, error) {
		return nil, fmt.Errorf("the encoding %q is not supported; e-invoices use UTF-8", charset)
	}
	return &Decoder{d: d, lim: lim}
}

// Depth is the nesting of the current element (1 within the root element).
func (d *Decoder) Depth() int { return d.depth }

// Token returns the next token: StartElement, EndElement or CharData (copied); comments
// and processing instructions are skipped. At the end of the document it returns io.EOF.
func (d *Decoder) Token() (xml.Token, error) {
	for {
		tok, err := d.d.Token()
		if err != nil {
			return nil, d.endError(err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return d.start(t)
		case xml.EndElement:
			d.depth--
			return t, nil
		case xml.CharData:
			if len(t) > d.lim.MaxText {
				return nil, fmt.Errorf("a text in the document is longer than %s", Size(int64(d.lim.MaxText)))
			}
			return t.Copy(), nil
		case xml.Directive:
			return nil, directiveError(t)
		}
	}
}

func (d *Decoder) start(t xml.StartElement) (xml.Token, error) {
	if d.depth == 0 && d.elements > 0 {
		return nil, errors.New("the document has more than one root element")
	}
	d.depth++
	d.elements++
	if d.depth > d.lim.MaxDepth {
		return nil, fmt.Errorf("the elements are nested deeper than %d levels", d.lim.MaxDepth)
	}
	if d.elements > d.lim.MaxElements {
		return nil, fmt.Errorf("the document has more than %d elements", d.lim.MaxElements)
	}
	return t.Copy(), nil
}

func (d *Decoder) endError(err error) error {
	if !errors.Is(err, io.EOF) {
		return d.syntaxError(err)
	}
	if d.elements == 0 {
		return errors.New("the document has no root element")
	}
	return io.EOF
}

func directiveError(t xml.Directive) error {
	if bytes.HasPrefix(bytes.TrimSpace(t), []byte("DOCTYPE")) {
		return errors.New("the document has a document type declaration (<!DOCTYPE>); e-invoices have none, it is refused for safety")
	}
	return errors.New("the document has a declaration (<!…>) that e-invoices do not use")
}

func (d *Decoder) syntaxError(err error) error {
	if se, ok := errors.AsType[*xml.SyntaxError](err); ok {
		return fmt.Errorf("the document is not well-formed XML: line %d: %s", se.Line, strings.TrimPrefix(se.Msg, "xml: "))
	}
	return fmt.Errorf("the document cannot be read: %w", err)
}
