package main

import (
	"os"
	"strings"
	"testing"
)

func TestRenderToTempWritesSelfContainedFile(t *testing.T) {
	path, err := renderToTemp("../../files/iris.wddx")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	if !strings.HasSuffix(path, ".html") {
		t.Errorf("path = %q, want .html", path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "<!DOCTYPE html>") || !strings.Contains(s, "sepal_length") {
		t.Error("rendered file missing expected content")
	}
	// Fully self-contained: no server endpoints. Use specific artifacts, since
	// the inlined SheetJS blob could contain bare substrings like "/export".
	if strings.Contains(s, `fetch('/ping')`) || strings.Contains(s, `action="/export"`) {
		t.Error("rendered file references a server endpoint")
	}
}

func TestRenderToTempParseError(t *testing.T) {
	if _, err := renderToTemp("nope.wddx"); err == nil {
		t.Fatal("expected error for missing file")
	}
}
