package wddx

import "testing"

func TestFindQueriesRoot(t *testing.T) {
	p, err := ParseFile("../../files/iris.wddx")
	if err != nil {
		t.Fatal(err)
	}
	qs := FindQueries(p.Root)
	if len(qs) != 1 || qs[0].Path != "" || qs[0].RS.RowCount != 9 {
		t.Fatalf("qs = %+v", qs)
	}
}

func TestFindQueriesNested(t *testing.T) {
	p, err := ParseFile("../../files/LargeWddxSample.wddx")
	if err != nil {
		t.Fatal(err)
	}
	qs := FindQueries(p.Root)
	if len(qs) == 0 {
		t.Fatal("no queries found")
	}
	found := false
	for _, q := range qs {
		if q.Path == "RECORDS.HEADER" {
			found = true
			if q.RS.RowCount != 1 {
				t.Fatalf("HEADER rows = %d", q.RS.RowCount)
			}
		}
	}
	if !found {
		t.Fatalf("RECORDS.HEADER not in %+v", qs)
	}
}

func TestLookup(t *testing.T) {
	p, err := ParseFile("../../files/LargeWddxSample.wddx")
	if err != nil {
		t.Fatal(err)
	}
	v, err := Lookup(p.Root, "records.header") // case-insensitive
	if err != nil {
		t.Fatal(err)
	}
	if v.(*Recordset).RowCount != 1 {
		t.Fatalf("rows = %d", v.(*Recordset).RowCount)
	}
	if _, err := Lookup(p.Root, "RECORDS.MISSING"); err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestLookupArrayIndexOneBased(t *testing.T) {
	arr := Array{String("first"), String("second")}
	st := NewStruct()
	st.Set("ITEMS", arr)
	v, err := Lookup(st, "ITEMS[2]")
	if err != nil {
		t.Fatal(err)
	}
	if v.(String) != "second" {
		t.Fatalf("got %v", v)
	}
	if _, err := Lookup(st, "ITEMS[0]"); err == nil {
		t.Fatal("index 0 must error (1-based)")
	}
	if _, err := Lookup(st, "ITEMS[3]"); err == nil {
		t.Fatal("out of range must error")
	}
}
