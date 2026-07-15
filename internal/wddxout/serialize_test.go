package wddxout

import (
	"reflect"
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func TestSerializeScalarsAndEscapes(t *testing.T) {
	st := wddx.NewStruct()
	st.Set("s", wddx.String("a<b&c"))
	st.Set("n", wddx.Number(2.0))
	st.Set("b", wddx.Bool(true))
	st.Set("nul", wddx.Null{})
	out, err := Serialize(st)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<wddxPacket version='1.0'><header/><data>",
		"<var name='s'><string>a&lt;b&amp;c</string></var>",
		"<var name='n'><number>2</number></var>",
		"<var name='b'><boolean value='true'/></var>",
		"<var name='nul'><null/></var>",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestSerializeControlChar(t *testing.T) {
	out, err := Serialize(wddx.String("a\nb"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<char code='0a'/>") {
		t.Fatalf("newline not escaped: %s", out)
	}
}

func TestRoundTripSyntheticValues(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "N", Type: "number"}, {Name: "S", Type: "string"}},
		RowCount: 1,
		Columns: [][]wddx.Value{
			{wddx.Number(1)},
			{wddx.String("x")},
		},
	}
	st := wddx.NewStruct()
	st.Set("bin", wddx.Binary("hello"))
	st.Set("arr", wddx.Array{wddx.Number(1), wddx.String("two"), wddx.Null{}})
	st.Set("rs", rs)
	out, err := Serialize(st)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<field name='N' type='number'>") {
		t.Fatalf("type attribute not re-emitted: %s", out)
	}
	p, err := wddx.Parse(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(wddx.Value(st), p.Root) {
		t.Fatalf("synthetic round trip not equal:\n%s", out)
	}
}

func TestRoundTripSampleFiles(t *testing.T) {
	for _, name := range []string{"iris.wddx", "LargeWddxSample.wddx", "earthquakes.wddx"} {
		p, err := wddx.ParseFile("../../files/" + name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out, err := Serialize(p.Root)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		p2, err := wddx.Parse(strings.NewReader(out))
		if err != nil {
			t.Fatalf("%s reparse: %v", name, err)
		}
		if !reflect.DeepEqual(p.Root, p2.Root) {
			t.Fatalf("%s: round trip not equal", name)
		}
	}
}
