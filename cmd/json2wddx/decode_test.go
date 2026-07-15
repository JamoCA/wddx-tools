package main

import (
	"encoding/json"
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func dec(t *testing.T, src string) wddx.Value {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(src))
	d.UseNumber()
	v, err := decodeJSON(d)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDecodePreservesKeyOrder(t *testing.T) {
	v := dec(t, `{"zeta":1,"alpha":{"b":null,"a":true},"list":[1,"x"]}`)
	st := v.(*wddx.Struct)
	if got := st.Keys(); got[0] != "zeta" || got[1] != "alpha" || got[2] != "list" {
		t.Fatalf("keys = %v", got)
	}
	inner, _ := st.Get("alpha")
	if got := inner.(*wddx.Struct).Keys(); got[0] != "b" {
		t.Fatalf("inner keys = %v", got)
	}
	lv, _ := st.Get("list")
	arr := lv.(wddx.Array)
	if arr[0].(wddx.Number) != 1 || arr[1].(wddx.String) != "x" {
		t.Fatalf("arr = %v", arr)
	}
}

func TestDetectCFQuery(t *testing.T) {
	v := dec(t, `{"COLUMNS":["ID","NAME"],"DATA":[[1,"a"],[2,null]]}`)
	rs, ok := detectCFQuery(v)
	if !ok {
		t.Fatal("cfquery shape not detected")
	}
	if rs.RowCount != 2 || len(rs.Fields) != 2 || rs.Fields[1].Name != "NAME" {
		t.Fatalf("rs = %+v", rs)
	}
	if rs.Cell(1, 1).Kind() != wddx.KindNull {
		t.Fatal("null cell lost")
	}
	if _, ok := detectCFQuery(dec(t, `{"COLUMNS":[1],"other":2}`)); ok {
		t.Fatal("false positive")
	}
}

func TestArrayToRecordset(t *testing.T) {
	v := dec(t, `[{"id":1,"name":"a"},{"id":2,"name":"b"}]`)
	rs, err := arrayToRecordset(v)
	if err != nil {
		t.Fatal(err)
	}
	if rs.RowCount != 2 || rs.Fields[0].Name != "id" {
		t.Fatalf("rs = %+v", rs)
	}
	if _, err := arrayToRecordset(dec(t, `[{"id":1},{"other":2}]`)); err == nil {
		t.Fatal("mismatched keys must error")
	}
}
