package export

import (
	"testing"

	"wddx-tools/internal/wddx"
)

func TestJSONObjectsShape(t *testing.T) {
	got, err := JSON(sampleRS(), JSONOptions{Shape: ShapeObjects})
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"ID":1,"NAME":"plain"},{"ID":2,"NAME":null}]`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestJSONCFQueryShape(t *testing.T) {
	got, err := JSON(sampleRS(), JSONOptions{Shape: ShapeCFQuery})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"COLUMNS":["ID","NAME"],"DATA":[[1,"plain"],[2,null]]}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestJSONStructOrderAndTypes(t *testing.T) {
	st := wddx.NewStruct()
	st.Set("zeta", wddx.Number(2.0))
	st.Set("alpha", wddx.Bool(false))
	st.Set("nil", wddx.Null{})
	st.Set("bin", wddx.Binary("hi"))
	got, err := JSON(st, JSONOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"zeta":2,"alpha":false,"nil":null,"bin":"aGk="}`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestJSONArrayAndEscaping(t *testing.T) {
	arr := wddx.Array{wddx.String("a\"b"), wddx.Number(1.5)}
	got, err := JSON(arr, JSONOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := `["a\"b",1.5]`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestJSONNoHTMLEscaping(t *testing.T) {
	got, err := JSON(wddx.String("<b>a&b</b>"), JSONOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `"<b>a&b</b>"` {
		t.Fatalf("got %s", got)
	}
}

func TestJSVarWrapper(t *testing.T) {
	got, err := JS(wddx.Array{wddx.Number(1)}, "rows", JSONOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "var rows = [1];\n" {
		t.Fatalf("got %q", got)
	}
}
