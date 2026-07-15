// Package wddx parses WDDX 0.9/1.0 packets into a typed data model.
package wddx

import (
	"strings"
	"time"
)

type Kind int

const (
	KindString Kind = iota
	KindNumber
	KindBool
	KindDateTime
	KindNull
	KindBinary
	KindArray
	KindStruct
	KindRecordset
)

// Value is any WDDX data value.
type Value interface {
	Kind() Kind
}

type String string

func (String) Kind() Kind { return KindString }

type Number float64

func (Number) Kind() Kind { return KindNumber }

type Bool bool

func (Bool) Kind() Kind { return KindBool }

// DateTime records whether the source packet carried a timezone offset so
// exporters can format zone-less values without inventing a zone.
type DateTime struct {
	Time    time.Time
	HasZone bool
}

func (DateTime) Kind() Kind { return KindDateTime }

type Null struct{}

func (Null) Kind() Kind { return KindNull }

type Binary []byte

func (Binary) Kind() Kind { return KindBinary }

type Array []Value

func (Array) Kind() Kind { return KindArray }

// Struct is an insertion-ordered string-keyed collection. Keys preserve
// their original case.
type Struct struct {
	keys   []string
	values map[string]Value
}

func NewStruct() *Struct {
	return &Struct{values: map[string]Value{}}
}

func (s *Struct) Kind() Kind { return KindStruct }

func (s *Struct) Set(key string, v Value) {
	if _, ok := s.values[key]; !ok {
		s.keys = append(s.keys, key)
	}
	s.values[key] = v
}

func (s *Struct) Get(key string) (Value, bool) {
	v, ok := s.values[key]
	return v, ok
}

func (s *Struct) Keys() []string { return s.keys }

func (s *Struct) Len() int { return len(s.keys) }

type Field struct {
	Name string
	Type string
}

// Recordset stores tabular data column-major, matching the wire format:
// Columns[colIdx][rowIdx].
type Recordset struct {
	Fields   []Field
	RowCount int
	Columns  [][]Value
}

func (*Recordset) Kind() Kind { return KindRecordset }

func (r *Recordset) Cell(row, col int) Value { return r.Columns[col][row] }

func (r *Recordset) FieldIndex(name string) int {
	for i, f := range r.Fields {
		if strings.EqualFold(f.Name, name) {
			return i
		}
	}
	return -1
}
