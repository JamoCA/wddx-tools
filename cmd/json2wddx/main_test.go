package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFlagsAfterFile(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.json")
	os.WriteFile(in, []byte(`[{"id":1},{"id":2}]`), 0644)
	outPath := filepath.Join(dir, "out.wddx")
	var stdout, stderr bytes.Buffer
	code := run([]string{in, "--out", outPath, "--recordset"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("--out ignored: %v", err)
	}
	if !strings.Contains(string(data), "<recordset rowCount='2'") {
		t.Fatalf("--recordset ignored: %s", data)
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout when --out used: %s", stdout.String())
	}
}

func TestRunStdinToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, strings.NewReader(`{"a":1}`), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "<var name='a'><number>1</number></var>") {
		t.Fatalf("stdout: %s", stdout.String())
	}
}
