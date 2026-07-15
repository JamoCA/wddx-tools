package render

import (
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func TestSheetJSEmbedded(t *testing.T) {
	if len(sheetJS) < 100000 {
		t.Fatalf("sheetJS looks too small (%d bytes) - is the vendored file present?", len(sheetJS))
	}
	if !strings.Contains(sheetJS, "XLSX") {
		t.Error("embedded SheetJS does not mention the XLSX global")
	}
}

func TestNeedsSheetJS(t *testing.T) {
	rs := &wddx.Recordset{Fields: []wddx.Field{{Name: "A"}}, RowCount: 0, Columns: [][]wddx.Value{{}}}
	if !needsSheetJS(rs) {
		t.Error("recordset root should need SheetJS")
	}
	if needsSheetJS(wddx.String("x")) {
		t.Error("scalar root should not need SheetJS")
	}
	st := wddx.NewStruct()
	st.Set("k", wddx.Number(1))
	if needsSheetJS(st) {
		t.Error("query-less struct should not need SheetJS")
	}
}
