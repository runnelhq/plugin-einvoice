package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

// explodeConfig is the configuration of einvoice.lines and einvoice.taxes: each incoming
// record names an invoice, each outgoing record is a line or a tax of it.
type explodeConfig struct {
	Field     string `json:"field" doc:"Field of the incoming records with the path of the invoice file (relative to the project folder), or with its XML if content is xml" schema:"required,format=runnel-field,example=path"`
	Content   string `json:"content" doc:"What the field holds: path (a file, e.g. from file.list) or xml (the XML itself)" schema:"enum=path|xml,default=path"`
	KeepInput *bool  `json:"keepInput" doc:"Keep the fields of the incoming record in every outgoing record; false: only the fields of the invoice" schema:"default=true"`
	Prefix    string `json:"prefix" doc:"Text put before the names of the new fields, e.g. inv_, to avoid clashes with fields of the input"`
	MaxSize   int64  `json:"maxSize" doc:"Largest document in bytes; at most 104857600 (100 MiB)" schema:"default=10485760"`
}

func (c explodeConfig) keep() bool { return c.KeepInput == nil || *c.KeepInput }

// column is an outgoing field and how to take it from the invoice and an item of it.
type column[T any] struct {
	name, typ, doc string
	value          func(inv *invoice.Invoice, item *T) any
}

// explosion is a transform that turns an invoice into records of its items.
type explosion[T any] struct {
	columns []column[T]
	items   func(inv *invoice.Invoice) []T
}

func (e explosion[T]) fields(c explodeConfig) runnel.Fields {
	out := make(runnel.Fields, 0, len(e.columns))
	for _, col := range e.columns {
		out = append(out, runnel.Field{Name: c.Prefix + col.name, Type: col.typ})
	}
	return out
}

func (e explosion[T]) outputs() []runnel.OutputField {
	out := make([]runnel.OutputField, 0, len(e.columns))
	for _, col := range e.columns {
		out = append(out, runnel.OutputField{Name: "<prefix>" + col.name, Type: col.typ, Description: col.doc})
	}
	return out
}

// run reads the invoice of every incoming record and emits a record per item.
func (e explosion[T]) run(ctx context.Context, s *runnel.Stream, c explodeConfig) error {
	added := e.fields(c)
	for {
		b, ok, err := s.Next(ctx)
		if err != nil || !ok {
			return err
		}
		at := b.Fields.Index(c.Field)
		if at < 0 {
			return fmt.Errorf("field %q is not in the records", c.Field)
		}
		out, good, bad := e.batch(s.ProjectDir, c, b, at, added)
		if err := s.Emit(ctx, runnel.ToMain, out, good); err != nil {
			return err
		}
		if err := s.Emit(ctx, runnel.ToError, runnel.ErrorFields(b.Fields), bad); err != nil {
			return err
		}
	}
}

// batch turns the rows of a batch into the outgoing fields, the good rows and the rows for
// the error link.
func (e explosion[T]) batch(projectDir string, c explodeConfig, b runnel.Batch, at int, added runnel.Fields) (runnel.Fields, [][]any, [][]any) {
	out := added
	if c.keep() {
		out = append(slices.Clone(b.Fields), added...)
	}
	var good, bad [][]any
	for _, row := range b.Rows {
		rows, err := e.rowsOf(projectDir, c, row[at])
		if err != nil {
			bad = append(bad, runnel.ErrorRow(row, err.Error(), c.Field))
			continue
		}
		for _, r := range rows {
			if c.keep() {
				r = append(slices.Clone(row), r...)
			}
			good = append(good, r)
		}
	}
	return out, good, bad
}

func (e explosion[T]) rowsOf(projectDir string, c explodeConfig, v any) ([][]any, error) {
	text, _ := v.(string)
	if text == "" {
		return nil, errors.New("the field is empty")
	}
	src := source{Path: text, MaxSize: c.MaxSize}
	if c.Content == "xml" {
		src = source{XML: text, MaxSize: c.MaxSize}
	}
	doc, err := parse(projectDir, detectConfig{source: src, FailOnUnsupported: true})
	if err != nil {
		return nil, err
	}
	items := e.items(doc.invoice)
	rows := make([][]any, 0, len(items))
	for i := range items {
		row := make([]any, 0, len(e.columns))
		for _, col := range e.columns {
			value, err := typed(col, col.value(doc.invoice, &items[i]))
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i+1, err)
			}
			row = append(row, value)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// typed checks a value against the type of its field: decimals must be numbers with a point,
// dates YYYY-MM-DD; empty values are null.
func typed[T any](col column[T], v any) (any, error) {
	switch x := v.(type) {
	case invoice.Amount:
		if x.Text == "" {
			return nil, nil //nolint:nilnil // null is the value of an empty amount
		}
		if !x.Valid() {
			return nil, fmt.Errorf("%s %q is not a decimal number", col.name, x.Text)
		}
		return x.Text, nil
	case string:
		if x == "" {
			return nil, nil //nolint:nilnil // null is the value of an empty text
		}
		if col.typ == runnel.TypeDate {
			if _, err := time.Parse(time.DateOnly, x); err != nil {
				return nil, fmt.Errorf("%s %q is not a date", col.name, x)
			}
		}
		return x, nil
	}
	return v, nil
}

// init checks the configuration and names the outgoing fields.
func (e explosion[T]) init(_ context.Context, in runnel.InitInput, c explodeConfig) runnel.InitResult {
	var res runnel.InitResult
	problem := func(path, msg string) { res.Problems = append(res.Problems, runnel.Problem{Path: path, Message: msg}) }
	if c.Field != "" && !in.Input.Open && in.Input.Fields.Index(c.Field) < 0 {
		problem("field", fmt.Sprintf("field %q is not in the input", c.Field))
	}
	added := e.fields(c)
	out := added
	if c.keep() {
		for _, f := range added {
			if in.Input.Fields.Index(f.Name) >= 0 {
				problem("prefix", fmt.Sprintf("field %q exists already in the input; set a prefix or keepInput false", f.Name))
			}
		}
		out = append(slices.Clone(in.Input.Fields), added...)
	}
	res.Output = &runnel.RecordSchema{Fields: out, Open: c.keep() && in.Input.Open}
	return res
}
