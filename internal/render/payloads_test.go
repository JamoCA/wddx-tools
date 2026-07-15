package render

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

func decodeDataURI(t *testing.T, uri string) []byte {
	t.Helper()
	i := strings.Index(uri, ";base64,")
	if i < 0 {
		t.Fatalf("not a base64 data URI: %.40s", uri)
	}
	b, err := base64.StdEncoding.DecodeString(uri[i+len(";base64,"):])
	if err != nil {
		t.Fatalf("bad base64: %v", err)
	}
	return b
}

func sampleRS() *wddx.Recordset {
	return &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "A"}, {Name: "B"}},
		RowCount: 2,
		Columns: [][]wddx.Value{
			{wddx.Number(1), wddx.Number(2)},
			{wddx.String("x"), wddx.Null{}},
		},
	}
}

func TestQueryPayloadsMatchExportCSV(t *testing.T) {
	rs := sampleRS()
	pls := queryPayloads(rs, "sample", "")
	var csv *downloadPayload
	for i := range pls {
		if pls[i].Label == "CSV" {
			csv = &pls[i]
		}
	}
	if csv == nil {
		t.Fatal("no CSV payload")
	}
	var want bytes.Buffer
	if err := export.CSV(rs, &want, export.CSVOptions{Delimiter: export.Delimiters["csv"]}); err != nil {
		t.Fatal(err)
	}
	if got := decodeDataURI(t, csv.DataURI); !bytes.Equal(got, want.Bytes()) {
		t.Errorf("CSV payload not byte-identical to export.CSV\ngot:  %q\nwant: %q", got, want.Bytes())
	}
	if csv.Filename != "sample.csv" {
		t.Errorf("filename = %q, want sample.csv", csv.Filename)
	}
}

func TestQueryPayloadsSQLDialectsAndCFQuery(t *testing.T) {
	pls := queryPayloads(sampleRS(), "sample", "")
	labels := map[string]bool{}
	for _, p := range pls {
		labels[p.Label] = true
	}
	for _, want := range []string{"SQL:mssql", "SQL:mysql", "SQL:ansi", "JSON", "JSON:cfquery", "JS", "HTML", "Markdown", "TSV", "PSV", "SSV"} {
		if !labels[want] {
			t.Errorf("missing payload %q", want)
		}
	}
}

func TestQueryPayloadsNestedPathFilename(t *testing.T) {
	pls := queryPayloads(sampleRS(), "big", "RECORDS.HEADER")
	for _, p := range pls {
		if p.Label == "CSV" && p.Filename != "big.RECORDS.HEADER.csv" {
			t.Errorf("nested CSV filename = %q", p.Filename)
		}
	}
}

func TestQueryDataJSONTypes(t *testing.T) {
	b, err := queryDataJSON(sampleRS())
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"cols":["A","B"]`, `"types":["number","string"]`, `"rows":[[1,"x"],[2,null]]`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %s", want, s)
		}
	}
}
