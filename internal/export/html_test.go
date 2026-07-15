package export

import (
	"bytes"
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func TestHTMLTable(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "V"}},
		RowCount: 1,
		Columns:  [][]wddx.Value{{wddx.String("<b>&x</b>")}},
	}
	var b bytes.Buffer
	if err := HTML(rs, &b, "test"); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "&lt;b&gt;&amp;x&lt;/b&gt;") {
		t.Fatalf("value not escaped: %s", out)
	}
	if !strings.Contains(out, "<th>V</th>") || !strings.Contains(out, "<title>test</title>") {
		t.Fatalf("structure missing: %s", out)
	}
}
