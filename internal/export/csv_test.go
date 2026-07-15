package export

import (
	"bytes"
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func sampleRS() *wddx.Recordset {
	return &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "ID", Type: "number"}, {Name: "NAME", Type: "string"}},
		RowCount: 2,
		Columns: [][]wddx.Value{
			{wddx.Number(1), wddx.Number(2)},
			{wddx.String("plain"), wddx.Null{}},
		},
	}
}

func TestCSVBasic(t *testing.T) {
	var b bytes.Buffer
	if err := CSV(sampleRS(), &b, CSVOptions{Delimiter: ','}); err != nil {
		t.Fatal(err)
	}
	want := "ID,NAME\r\n1,plain\r\n2,\r\n"
	if b.String() != want {
		t.Fatalf("got %q, want %q", b.String(), want)
	}
}

func TestCSVQuotingAndDelimiters(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "V", Type: "string"}},
		RowCount: 1,
		Columns:  [][]wddx.Value{{wddx.String("a|b,\"q\"\nline2")}},
	}
	var b bytes.Buffer
	if err := CSV(rs, &b, CSVOptions{Delimiter: '|'}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "\"a|b,\"\"q\"\"\nline2\"") {
		t.Fatalf("value not quoted correctly: %q", out)
	}
}

func TestCSVBOM(t *testing.T) {
	var b bytes.Buffer
	if err := CSV(sampleRS(), &b, CSVOptions{Delimiter: ',', BOM: true}); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("missing BOM")
	}
}
