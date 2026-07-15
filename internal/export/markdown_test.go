package export

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"wddx-tools/internal/wddx"
)

func TestMarkdownTable(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "A"}, {Name: "B"}},
		RowCount: 1,
		Columns: [][]wddx.Value{
			{wddx.String("pipe|here")},
			{wddx.String("line1\nline2")},
		},
	}
	var b bytes.Buffer
	if err := Markdown(rs, &b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "| A | B |") || !strings.Contains(out, "| --- | --- |") {
		t.Fatalf("header wrong: %s", out)
	}
	if !strings.Contains(out, `pipe\|here`) || !strings.Contains(out, "line1<br>line2") {
		t.Fatalf("escaping wrong: %s", out)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("boom") }

func TestMarkdownPropagatesWriteError(t *testing.T) {
	rs := &wddx.Recordset{Fields: []wddx.Field{{Name: "A"}}, RowCount: 1,
		Columns: [][]wddx.Value{{wddx.String("x")}}}
	if err := Markdown(rs, failWriter{}); err == nil {
		t.Fatal("expected write error to propagate")
	}
	if err := HTML(rs, failWriter{}, "t"); err == nil {
		t.Fatal("expected HTML write error to propagate")
	}
}
