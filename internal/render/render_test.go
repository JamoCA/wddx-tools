package render

import (
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func TestPageQueryRoot(t *testing.T) {
	p, err := wddx.ParseFile("../../files/iris.wddx")
	if err != nil {
		t.Fatal(err)
	}
	html, err := Page(p, "iris.wddx")
	if err != nil {
		t.Fatal(err)
	}
	s := string(html)
	for _, want := range []string{
		"<th", "sepal_length", "setosa", "9 rows",
		`class="dl"`, `data:text/csv;base64,`, // baked CSV download
		`class="filter"`, `class="rownum"`, // grid features
		`button class="xlsx"`, // client-side XLSX
		`window.__WDDX_Q`,     // typed data block
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q", want)
		}
	}
	// Server endpoints must be gone. Use specific artifacts (bare substrings
	// like "/export" could false-match inside the inlined SheetJS blob).
	for _, gone := range []string{`action="/export"`, `fetch('/ping')`} {
		if strings.Contains(s, gone) {
			t.Fatalf("stale server artifact present: %q", gone)
		}
	}
	// iris.wddx has a query, so SheetJS must be inlined.
	if !strings.Contains(s, "XLSX") || len(html) < 100000 {
		t.Fatalf("SheetJS not inlined for a query packet (len=%d)", len(html))
	}
}

func TestPageComplexRoot(t *testing.T) {
	p, err := wddx.ParseFile("../../files/LargeWddxSample.wddx")
	if err != nil {
		t.Fatal(err)
	}
	s := string(mustPage(t, p, "LargeWddxSample.wddx"))
	if !strings.Contains(s, "<details") || !strings.Contains(s, "USERID") {
		t.Fatal("tree structure missing")
	}
	// Nested query renders a grid with its own baked downloads.
	if !strings.Contains(s, "RECORDS.HEADER") {
		t.Fatal("nested query missing")
	}
	// Non-recordset root gets a whole-packet JSON download link.
	if !strings.Contains(s, "Export as JSON") || !strings.Contains(s, `data:application/json;base64,`) {
		t.Fatal("root export-as-JSON link missing")
	}
}

func TestPageScalarRootNoSheetJS(t *testing.T) {
	st := wddx.NewStruct()
	st.Set("k", wddx.String("v"))
	html := mustPage(t, &wddx.Packet{Version: "1.0", Root: st}, "t.wddx")
	// No query -> SheetJS not inlined -> page stays small.
	if len(html) > 50000 {
		t.Fatalf("query-less page unexpectedly large (%d) - SheetJS inlined?", len(html))
	}
}

func TestPageEscapesValues(t *testing.T) {
	st := wddx.NewStruct()
	st.Set("x", wddx.String("<script>alert(1)</script>"))
	html := mustPage(t, &wddx.Packet{Version: "1.0", Root: st}, "t.wddx")
	if strings.Contains(string(html), "<script>alert(1)</script>") {
		t.Fatal("value not HTML-escaped")
	}
}

// TestPageEmbeddedTypedDataEscapesScriptBreakout guards against DOM XSS via a
// recordset string cell containing a literal "</script>" sequence. The
// embedded typed-data JSON (window.__WDDX_Q[...]) sits inside an inline
// <script> block; the browser's HTML parser closes that block on the raw
// bytes "</script" regardless of JS string context, so the JSON encoder must
// HTML-escape "<" (and friends) even though the download payloads do not.
func TestPageEmbeddedTypedDataEscapesScriptBreakout(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "x"}},
		RowCount: 1,
		Columns: [][]wddx.Value{
			{wddx.String("</script><script>alert(1)</script>")},
		},
	}
	html := mustPage(t, &wddx.Packet{Version: "1.0", Root: rs}, "t.wddx")
	s := string(html)
	if strings.Contains(s, "</script><script>alert(1)") {
		t.Fatal("XSS: raw </script><script>alert(1) breakout sequence present in page bytes")
	}
	// The value must still round-trip through the embedded JSON (as the
	// HTML-escaped form), so the grid/SheetJS view is unaffected.
	if !strings.Contains(s, `</script`) {
		t.Fatal("escaped form of </script not found in embedded typed data")
	}
}

// TestPageJSSortIsPerColumnBasis guards against regressing the sort
// comparator back to a per-pair numeric/string decision (parseFloat on each
// operand), which is not a valid strict weak ordering for a column mixing
// numeric and non-numeric text (e.g. "9", "10", "8a" cycles under that
// scheme). The fix decides the numeric/string basis once per column via a
// full-column scan, mirroring internal/gridmodel's Visible().
func TestPageJSSortIsPerColumnBasis(t *testing.T) {
	if !strings.Contains(pageJS, "rows.every(") {
		t.Fatal("pageJS sort handler no longer scans the column once to decide numeric basis")
	}
	if strings.Contains(pageJS, "parseFloat(") {
		t.Fatal("pageJS sort handler reintroduced parseFloat() (per-pair numeric coercion)")
	}
}

func mustPage(t *testing.T, p *wddx.Packet, name string) []byte {
	t.Helper()
	html, err := Page(p, name)
	if err != nil {
		t.Fatal(err)
	}
	return html
}
