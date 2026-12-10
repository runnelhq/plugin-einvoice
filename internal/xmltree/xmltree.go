// Package xmltree reads a document into a small tree of elements and finds elements by
// simple paths. E-invoices are small enough to hold in memory; the limits of xmlsafe apply
// while reading.
package xmltree

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/xmlsafe"
)

// Node is an element.
type Node struct {
	Name     xml.Name
	Attr     []xml.Attr
	Text     string // the text directly in the element, trimmed
	Children []*Node
}

// Parse reads a document checked with xmlsafe.Prepare and returns its root element.
func Parse(data []byte, lim xmlsafe.Limits) (*Node, error) {
	d := xmlsafe.NewDecoder(data, lim)
	var stack []*Node
	var root *Node
	var text strings.Builder
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return root, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &Node{Name: t.Name, Attr: t.Attr}
			if len(stack) == 0 {
				root = n
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, n)
			}
			stack = append(stack, n)
			text.Reset()
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			n := stack[len(stack)-1]
			if len(n.Children) == 0 {
				n.Text = strings.TrimSpace(text.String())
			}
			stack = stack[:len(stack)-1]
			text.Reset()
		}
	}
}

// AttrValue returns the value of an attribute without namespace.
func (n *Node) AttrValue(local string) string {
	if n == nil {
		return ""
	}
	for _, a := range n.Attr {
		if a.Name.Local == local && a.Name.Space == "" {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}

// Paths finds elements by paths in one syntax. A path is a list of steps separated by /;
// a step is prefix:local with a prefix of Namespaces, optionally followed by a condition
// [prefix:local=value] (a child with that text) or [@attr=value]. "!=" negates. The last
// step may be @attr to name an attribute (see Value).
type Paths struct {
	Namespaces map[string]string
}

// All returns the elements at path below n.
func (p Paths) All(n *Node, path string) []*Node {
	if n == nil {
		return nil
	}
	nodes := []*Node{n}
	for _, step := range steps(path) {
		if strings.HasPrefix(step, "@") {
			break
		}
		name, cond := p.step(step)
		var next []*Node
		for _, m := range nodes {
			for _, c := range m.Children {
				if c.Name == name && p.holds(c, cond) {
					next = append(next, c)
				}
			}
		}
		if len(next) == 0 {
			return nil
		}
		nodes = next
	}
	return nodes
}

// First returns the first element at path below n, or nil.
func (p Paths) First(n *Node, path string) *Node {
	if all := p.All(n, path); len(all) > 0 {
		return all[0]
	}
	return nil
}

// Value returns the text of the first element at path, or of its attribute if the path ends
// with @attr.
func (p Paths) Value(n *Node, path string) string {
	m := p.First(n, path)
	if m == nil {
		return ""
	}
	if s := steps(path); strings.HasPrefix(s[len(s)-1], "@") {
		return m.AttrValue(s[len(s)-1][1:])
	}
	return m.Text
}

// Values returns the texts of all elements at path.
func (p Paths) Values(n *Node, path string) []string {
	var out []string
	for _, m := range p.All(n, path) {
		if m.Text != "" {
			out = append(out, m.Text)
		}
	}
	return out
}

// steps splits a path at the slashes outside of conditions.
func steps(path string) []string {
	var out []string
	depth, start := 0, 0
	for i := range len(path) {
		switch path[i] {
		case '[':
			depth++
		case ']':
			depth--
		case '/':
			if depth == 0 {
				out = append(out, path[start:i])
				start = i + 1
			}
		}
	}
	return append(out, path[start:])
}

type condition struct {
	attr, child string
	value       string
	not         bool
}

func (p Paths) step(step string) (xml.Name, *condition) {
	var cond *condition
	if i := strings.IndexByte(step, '['); i >= 0 && strings.HasSuffix(step, "]") {
		expr := step[i+1 : len(step)-1]
		step = step[:i]
		c := &condition{}
		key, value, _ := strings.Cut(expr, "=")
		if strings.HasSuffix(key, "!") {
			c.not = true
			key = strings.TrimSuffix(key, "!")
		}
		c.value = value
		if strings.HasPrefix(key, "@") {
			c.attr = key[1:]
		} else {
			c.child = key
		}
		cond = c
	}
	return p.name(step), cond
}

func (p Paths) name(step string) xml.Name {
	prefix, local, ok := strings.Cut(step, ":")
	if !ok {
		return xml.Name{Local: step}
	}
	return xml.Name{Space: p.Namespaces[prefix], Local: local}
}

func (p Paths) holds(n *Node, c *condition) bool {
	if c == nil {
		return true
	}
	var v string
	if c.attr != "" {
		v = n.AttrValue(c.attr)
	} else {
		v = p.Value(n, c.child)
	}
	return (v == c.value) != c.not
}
