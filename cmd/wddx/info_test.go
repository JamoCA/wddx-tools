package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestInfoRootQuery(t *testing.T) {
	var b bytes.Buffer
	code := runInfo([]string{"../../files/earthquakes.wddx"}, &b)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, b.String())
	}
	out := b.String()
	for _, want := range []string{"wddx version: 1.0", "recordset (500 rows x 22 cols)", "(root)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestInfoNestedQueries(t *testing.T) {
	var b bytes.Buffer
	code := runInfo([]string{"../../files/LargeWddxSample.wddx"}, &b)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, b.String())
	}
	if !strings.Contains(b.String(), "RECORDS.HEADER") {
		t.Fatalf("missing RECORDS.HEADER in:\n%s", b.String())
	}
}

func TestInfoBadFile(t *testing.T) {
	var b bytes.Buffer
	if code := runInfo([]string{"info_test.go"}, &b); code == 0 {
		t.Fatal("expected non-zero exit for non-wddx file")
	}
}

func TestInfoJSONStructRoot(t *testing.T) {
	var b bytes.Buffer
	code := runInfo([]string{"--json", "../../files/LargeWddxSample.wddx"}, &b)
	if code != 0 {
		t.Fatalf("exit = %d, want 0; out=%s", code, b.String())
	}
	out := b.String()
	for _, want := range []string{
		`"version": "1.0"`,
		`"root": "struct"`,
		`"rootKeys": 7`,
		`"path": "RECORDS.HEADER"`,
		`"rows": 1`,
		`"cols": 61`,
		`"path": "RECORDS.DISTRIBUTION"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, `"rootLen"`) || strings.Contains(out, `"rootRows"`) {
		t.Errorf("struct root must not emit rootLen/rootRows:\n%s", out)
	}
}

func TestInfoJSONFlagAfterPositional(t *testing.T) {
	var b bytes.Buffer
	if code := runInfo([]string{"../../files/iris.wddx", "--json"}, &b); code != 0 {
		t.Fatalf("exit = %d; out=%s", code, b.String())
	}
	if !strings.Contains(b.String(), `"root": "recordset"`) {
		t.Errorf("iris.wddx root should be recordset:\n%s", b.String())
	}
	if !strings.Contains(b.String(), `"rootRows": 9`) {
		t.Errorf("recordset root should emit rootRows:\n%s", b.String())
	}
}

func TestInfoJSONParseError(t *testing.T) {
	var b bytes.Buffer
	if code := runInfo([]string{"--json", "does-not-exist.wddx"}, &b); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(b.String(), `"error"`) {
		t.Errorf("want error object:\n%s", b.String())
	}
}
