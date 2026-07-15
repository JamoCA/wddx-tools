package wddx

import (
	"reflect"
	"testing"
)

func TestStructPreservesInsertionOrder(t *testing.T) {
	s := NewStruct()
	s.Set("B", String("one"))
	s.Set("A", Number(2))
	s.Set("B", String("three")) // overwrite must keep original position
	if got, want := s.Keys(), []string{"B", "A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	v, ok := s.Get("B")
	if !ok || v.(String) != "three" {
		t.Fatalf("Get(B) = %v %v, want three true", v, ok)
	}
	if s.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", s.Len())
	}
}

func TestKinds(t *testing.T) {
	cases := []struct {
		v    Value
		want Kind
	}{
		{String("x"), KindString},
		{Number(1.5), KindNumber},
		{Bool(true), KindBool},
		{DateTime{}, KindDateTime},
		{Null{}, KindNull},
		{Binary{0x01}, KindBinary},
		{Array{String("a")}, KindArray},
		{NewStruct(), KindStruct},
		{&Recordset{}, KindRecordset},
	}
	for _, c := range cases {
		if c.v.Kind() != c.want {
			t.Errorf("%T.Kind() = %v, want %v", c.v, c.v.Kind(), c.want)
		}
	}
}

func TestRecordsetCellAndFieldIndex(t *testing.T) {
	rs := &Recordset{
		Fields:   []Field{{Name: "ID", Type: "number"}, {Name: "NAME", Type: "string"}},
		RowCount: 2,
		Columns: [][]Value{
			{Number(1), Number(2)},
			{String("a"), Null{}},
		},
	}
	if got := rs.Cell(1, 0); got.(Number) != 2 {
		t.Fatalf("Cell(1,0) = %v, want 2", got)
	}
	if got := rs.Cell(1, 1); got.Kind() != KindNull {
		t.Fatalf("Cell(1,1) kind = %v, want KindNull", got.Kind())
	}
	if rs.FieldIndex("name") != 1 {
		t.Fatalf("FieldIndex(name) = %d, want 1 (case-insensitive)", rs.FieldIndex("name"))
	}
	if rs.FieldIndex("missing") != -1 {
		t.Fatalf("FieldIndex(missing) should be -1")
	}
}
