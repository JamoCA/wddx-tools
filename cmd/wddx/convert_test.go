package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tmpCopy(t *testing.T, src string) string {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), filepath.Base(src))
	if err := os.WriteFile(dst, data, 0644); err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestConvertQueryToCSV(t *testing.T) {
	src := tmpCopy(t, "../../files/iris.wddx")
	out, rows, err := convertOne(src, convertOpts{Format: "csv"})
	if err != nil {
		t.Fatal(err)
	}
	if rows != 9 {
		t.Fatalf("rows = %d, want 9", rows)
	}
	if !strings.HasSuffix(out, "iris.csv") {
		t.Fatalf("out = %s", out)
	}
	data, _ := os.ReadFile(out)
	if !strings.HasPrefix(string(data), "sepal_length,sepal_width,petal_length,petal_width,species") {
		t.Fatalf("csv = %s", data[:80])
	}
}

func TestConvertNestedQueryViaPath(t *testing.T) {
	src := tmpCopy(t, "../../files/LargeWddxSample.wddx")
	out, _, err := convertOne(src, convertOpts{Format: "csv", Query: "RECORDS.HEADER"})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "VENDOR_ID") {
		t.Fatalf("csv = %.100s", data)
	}
}

func TestConvertNonQueryTabularFails(t *testing.T) {
	src := tmpCopy(t, "../../files/LargeWddxSample.wddx")
	_, _, err := convertOne(src, convertOpts{Format: "csv"})
	if err == nil {
		t.Fatal("expected error: struct root, no --query")
	}
	// The error must list available query paths.
	if !strings.Contains(err.Error(), "RECORDS.HEADER") {
		t.Fatalf("error should list paths, got: %v", err)
	}
}

func TestConvertStructToJSON(t *testing.T) {
	src := tmpCopy(t, "../../files/LargeWddxSample.wddx")
	out, rows, err := convertOne(src, convertOpts{Format: "json"})
	if err != nil {
		t.Fatal(err)
	}
	if rows != -1 {
		t.Fatalf("struct json export should have rows = -1, got %d", rows)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), `"USERID"`) {
		t.Fatalf("json = %.100s", data)
	}
}

func TestConvertOverwriteGuard(t *testing.T) {
	src := tmpCopy(t, "../../files/iris.wddx")
	if _, _, err := convertOne(src, convertOpts{Format: "json"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := convertOne(src, convertOpts{Format: "json"}); err == nil {
		t.Fatal("expected refusal without --overwrite")
	}
	if _, _, err := convertOne(src, convertOpts{Format: "json", Overwrite: true}); err != nil {
		t.Fatalf("overwrite should succeed: %v", err)
	}
}

func TestRunConvertBatchContinuesOnFailure(t *testing.T) {
	dir := t.TempDir()
	good := tmpCopy(t, "../../files/iris.wddx")
	bad := filepath.Join(dir, "bad.wddx")
	os.WriteFile(bad, []byte("not xml"), 0644)
	var b strings.Builder
	code := runConvert([]string{"--format", "json", good, bad}, &b)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(b.String(), "1 converted, 1 failed") {
		t.Fatalf("summary missing: %s", b.String())
	}
}

func TestConvertFailureLeavesNoPartialFile(t *testing.T) {
	src := tmpCopy(t, "../../files/LargeWddxSample.wddx")
	// struct root + csv without --query fails after outputPath would be computed
	_, _, err := convertOne(src, convertOpts{Format: "csv"})
	if err == nil {
		t.Fatal("expected failure")
	}
	out := strings.TrimSuffix(src, ".wddx") + ".csv"
	if _, statErr := os.Stat(out); statErr == nil {
		t.Fatalf("partial output left behind: %s", out)
	}
}

func TestRunConvertRejectsUnknownDialect(t *testing.T) {
	src := tmpCopy(t, "../../files/iris.wddx")
	var b strings.Builder
	code := runConvert([]string{src, "--format", "sql", "--dialect", "msql"}, &b)
	if code != 2 {
		t.Fatalf("exit = %d, want 2: %s", code, b.String())
	}
	if !strings.Contains(b.String(), "--dialect") {
		t.Fatalf("error should mention --dialect: %s", b.String())
	}
}

func TestRunConvertRejectsUnknownShape(t *testing.T) {
	src := tmpCopy(t, "../../files/iris.wddx")
	var b strings.Builder
	code := runConvert([]string{src, "--format", "json", "--shape", "rows"}, &b)
	if code != 2 {
		t.Fatalf("exit = %d, want 2: %s", code, b.String())
	}
	if !strings.Contains(b.String(), "--shape") {
		t.Fatalf("error should mention --shape: %s", b.String())
	}
}

func TestRunConvertFlagsAfterFiles(t *testing.T) {
	src := tmpCopy(t, "../../files/iris.wddx")
	var b strings.Builder
	code := runConvert([]string{src, "--format", "json", "--overwrite"}, &b)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, b.String())
	}
	if !strings.Contains(b.String(), "1 converted, 0 failed") {
		t.Fatalf("summary missing: %s", b.String())
	}
}

func TestConvertJSONManifest(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	code := runConvert([]string{
		"../../files/iris.wddx", "--format", "csv",
		"--out", dir, "--json",
	}, &b)
	if code != 0 {
		t.Fatalf("exit = %d, want 0; out=%s", code, b.String())
	}
	out := b.String()
	for _, want := range []string{
		`"converted": 1`,
		`"failed": 0`,
		`"format": "csv"`,
		`"status": "ok"`,
		`"rows": 9`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "iris.csv")); err != nil {
		t.Errorf("expected iris.csv written: %v", err)
	}
}

func TestConvertJSONFailureExit(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	code := runConvert([]string{
		"../../files/iris.wddx", "does-not-exist.wddx",
		"--format", "csv", "--out", dir, "--json",
	}, &b)
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (one failure)", code)
	}
	out := b.String()
	if !strings.Contains(out, `"failed": 1`) || !strings.Contains(out, `"status": "error"`) {
		t.Errorf("want one failure recorded:\n%s", out)
	}
	if !strings.Contains(out, `"converted": 1`) {
		t.Errorf("want the good file still converted:\n%s", out)
	}
}

func TestConvertJSONStructExportOmitsRows(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	// LargeWddxSample root is a struct; json export of the whole packet has no
	// single row count, so "rows" must be omitted for that entry.
	code := runConvert([]string{
		"../../files/LargeWddxSample.wddx", "--format", "json",
		"--out", dir, "--json",
	}, &b)
	if code != 0 {
		t.Fatalf("exit = %d; out=%s", code, b.String())
	}
	if strings.Contains(b.String(), `"rows"`) {
		t.Errorf("struct json export should omit rows:\n%s", b.String())
	}
}
