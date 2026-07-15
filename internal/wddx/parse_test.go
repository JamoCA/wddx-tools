package wddx

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func mustParse(t *testing.T, src string) *Packet {
	t.Helper()
	p, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func pkt(inner string) string {
	return "<wddxPacket version='1.0'><header/><data>" + inner + "</data></wddxPacket>"
}

func TestParseScalars(t *testing.T) {
	p := mustParse(t, pkt("<string>hello</string>"))
	if p.Version != "1.0" {
		t.Fatalf("Version = %q, want 1.0", p.Version)
	}
	if p.Root.(String) != "hello" {
		t.Fatalf("Root = %v", p.Root)
	}

	p = mustParse(t, pkt("<number>-12.456</number>"))
	if p.Root.(Number) != -12.456 {
		t.Fatalf("number = %v", p.Root)
	}

	p = mustParse(t, pkt("<boolean value='true'/>"))
	if p.Root.(Bool) != true {
		t.Fatalf("boolean = %v", p.Root)
	}

	p = mustParse(t, pkt("<null/>"))
	if p.Root.Kind() != KindNull {
		t.Fatalf("null kind = %v", p.Root.Kind())
	}

	// base64 "hi" == aGk=
	p = mustParse(t, pkt("<binary length='2'>aGk=</binary>"))
	if string(p.Root.(Binary)) != "hi" {
		t.Fatalf("binary = %q", p.Root)
	}
}

func TestParseStringCharEscapes(t *testing.T) {
	p := mustParse(t, pkt("<string>a<char code='0a'/>b</string>"))
	if p.Root.(String) != "a\nb" {
		t.Fatalf("string = %q, want a\\nb", p.Root)
	}
}

func TestParseDateTime(t *testing.T) {
	// Padded, no zone.
	p := mustParse(t, pkt("<dateTime>1998-06-12T04:32:12</dateTime>"))
	dt := p.Root.(DateTime)
	if dt.HasZone {
		t.Fatalf("HasZone = true, want false")
	}
	want := time.Date(1998, 6, 12, 4, 32, 12, 0, time.UTC)
	if !dt.Time.Equal(want) {
		t.Fatalf("time = %v, want %v", dt.Time, want)
	}

	// CF-style non-padded with short offset.
	p = mustParse(t, pkt("<dateTime>2007-1-3T9:5:0-8:0</dateTime>"))
	dt = p.Root.(DateTime)
	if !dt.HasZone {
		t.Fatalf("HasZone = false, want true")
	}
	_, off := dt.Time.Zone()
	if off != -8*3600 {
		t.Fatalf("offset = %d, want -28800", off)
	}
	if dt.Time.Day() != 3 || dt.Time.Hour() != 9 || dt.Time.Minute() != 5 {
		t.Fatalf("time = %v", dt.Time)
	}
}

func TestParseVersion09(t *testing.T) {
	src := "<wddxPacket version='0.9'><header/><data><string>x</string></data></wddxPacket>"
	p := mustParse(t, src)
	if p.Version != "0.9" || p.Root.(String) != "x" {
		t.Fatalf("got %v %v", p.Version, p.Root)
	}
}

func TestParseRejectsNonWddx(t *testing.T) {
	if _, err := Parse(strings.NewReader("<html><body/></html>")); err == nil {
		t.Fatal("expected error for non-wddx XML")
	}
	if _, err := Parse(strings.NewReader("not xml at all")); err == nil {
		t.Fatal("expected error for non-XML input")
	}
}

func TestParseRejectsEmbeddedDoctype(t *testing.T) {
	cases := []string{
		"<wddxPacket version='1.0'><header><!DOCTYPE x SYSTEM 'http://evil/x.dtd'><c/></header><data><string>x</string></data></wddxPacket>",
		pkt("<null><!DOCTYPE x SYSTEM 'http://evil/x.dtd'></null>"),
		pkt("<boolean value='true'><!DOCTYPE x SYSTEM 'http://evil/x.dtd'></boolean>"),
		pkt("<string>a<char code='0a'><!DOCTYPE x SYSTEM 'http://evil/x.dtd'></char>b</string>"),
	}
	for i, src := range cases {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("case %d: expected DOCTYPE rejection", i)
		}
	}
}

func TestParseArrayAndStruct(t *testing.T) {
	p := mustParse(t, pkt("<array length='2'><number>10</number><string>two</string></array>"))
	arr := p.Root.(Array)
	if len(arr) != 2 || arr[0].(Number) != 10 || arr[1].(String) != "two" {
		t.Fatalf("array = %v", arr)
	}

	p = mustParse(t, pkt("<struct><var name='s'><string>a</string></var><var name='n'><number>1</number></var></struct>"))
	st := p.Root.(*Struct)
	if got, want := st.Keys(), []string{"s", "n"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	v, _ := st.Get("n")
	if v.(Number) != 1 {
		t.Fatalf("n = %v", v)
	}
}

func TestParseRecordsetWithNulls(t *testing.T) {
	// A column whose leading cells are null and a later cell holds a value
	// exercises column-major parsing with interleaved nulls.
	src := pkt(`<recordset rowCount='3' fieldNames='A,B'>` +
		`<field name='A'><number>1</number><number>2</number><number>3</number></field>` +
		`<field name='B'><null/><null/><string>SilverSpring</string></field>` +
		`</recordset>`)
	p, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	rs := p.Root.(*Recordset)
	if rs.RowCount != 3 || len(rs.Fields) != 2 {
		t.Fatalf("rows=%d fields=%d, want 3 and 2", rs.RowCount, len(rs.Fields))
	}
	col := rs.FieldIndex("B")
	if rs.Cell(0, col).Kind() != KindNull || rs.Cell(1, col).Kind() != KindNull {
		t.Fatal("B[0] and B[1] should be null")
	}
	if rs.Cell(2, col).(String) != "SilverSpring" {
		t.Fatalf("B[2] = %v", rs.Cell(2, col))
	}
}

func TestParsePrettyPrintedComplexPacket(t *testing.T) {
	p, err := ParseFile("../../files/LargeWddxSample.wddx")
	if err != nil {
		t.Fatal(err)
	}
	st := p.Root.(*Struct)
	v, ok := st.Get("RECORDS")
	if !ok {
		t.Fatal("RECORDS key missing")
	}
	records := v.(*Struct)
	hv, ok := records.Get("HEADER")
	if !ok {
		t.Fatal("RECORDS.HEADER missing")
	}
	if hv.(*Recordset).RowCount != 1 {
		t.Fatalf("HEADER rows = %d, want 1", hv.(*Recordset).RowCount)
	}
}

func TestParseLargeQueryFile(t *testing.T) {
	p, err := ParseFile("../../files/earthquakes.wddx")
	if err != nil {
		t.Fatal(err)
	}
	rs := p.Root.(*Recordset)
	if rs.RowCount != 500 || len(rs.Fields) != 22 {
		t.Fatalf("rows=%d fields=%d, want 500 and 22", rs.RowCount, len(rs.Fields))
	}
}

func TestParseRecordsetRowCountMismatch(t *testing.T) {
	src := pkt("<recordset rowCount='2' fieldNames='A'><field name='A'><number>1</number></field></recordset>")
	if _, err := Parse(strings.NewReader(src)); err == nil {
		t.Fatal("expected error for rowCount mismatch")
	}
}

func encodeUTF16LE(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2+len(u)*2)
	b[0], b[1] = 0xFF, 0xFE // BOM
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2+i*2:], c)
	}
	return b
}

func TestParseUTF16LE(t *testing.T) {
	src := encodeUTF16LE(pkt("<string>caf&#233;</string>"))
	p, err := Parse(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if p.Root.(String) != "caf\u00e9" {
		t.Fatalf("got %q", p.Root)
	}
}

func TestParseUTF8BOM(t *testing.T) {
	src := append([]byte{0xEF, 0xBB, 0xBF}, []byte(pkt("<string>x</string>"))...)
	p, err := Parse(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if p.Root.(String) != "x" {
		t.Fatalf("got %q", p.Root)
	}
}

func TestParseLatin1Declaration(t *testing.T) {
	src := "<?xml version='1.0' encoding='ISO-8859-1'?>" + pkt("<string>caf\xe9</string>")
	p, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if p.Root.(String) != "caf\u00e9" {
		t.Fatalf("got %q", p.Root)
	}
}

func TestParseRejectsDoctype(t *testing.T) {
	src := "<!DOCTYPE wddxPacket SYSTEM 'http://evil/x.dtd'>" + pkt("<string>x</string>")
	if _, err := Parse(strings.NewReader(src)); err == nil {
		t.Fatal("expected DOCTYPE rejection")
	}
}

func TestParseRejectsNaNInf(t *testing.T) {
	for _, v := range []string{"NaN", "Inf", "+Inf", "-Inf"} {
		if _, err := Parse(strings.NewReader(pkt("<number>" + v + "</number>"))); err == nil {
			t.Errorf("%s accepted", v)
		}
	}
}

func TestParseRejectsDeepNesting(t *testing.T) {
	inner := strings.Repeat("<array length='1'>", 100) + "<number>1</number>" + strings.Repeat("</array>", 100)
	if _, err := Parse(strings.NewReader(pkt(inner))); err == nil {
		t.Fatal("expected depth limit error")
	}
}

func TestParseTruncated(t *testing.T) {
	full := pkt("<string>abc</string>")
	if _, err := Parse(strings.NewReader(full[:len(full)/2])); err == nil {
		t.Fatal("expected error for truncated input")
	}
}
