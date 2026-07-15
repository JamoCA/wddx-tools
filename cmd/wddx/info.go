package main

import (
	"fmt"
	"io"

	"wddx-tools/internal/wddx"
)

func describeValue(v wddx.Value) string {
	switch t := v.(type) {
	case *wddx.Recordset:
		return fmt.Sprintf("recordset (%d rows x %d cols)", t.RowCount, len(t.Fields))
	case *wddx.Struct:
		return fmt.Sprintf("struct (%d keys)", t.Len())
	case wddx.Array:
		return fmt.Sprintf("array (%d items)", len(t))
	case wddx.String:
		return "string"
	case wddx.Number:
		return "number"
	case wddx.Bool:
		return "boolean"
	case wddx.DateTime:
		return "dateTime"
	case wddx.Null:
		return "null"
	case wddx.Binary:
		return fmt.Sprintf("binary (%d bytes)", len(t))
	}
	return "unknown"
}

func rootKind(v wddx.Value) string {
	switch v.(type) {
	case *wddx.Recordset:
		return "recordset"
	case *wddx.Struct:
		return "struct"
	case wddx.Array:
		return "array"
	case wddx.String:
		return "string"
	case wddx.Number:
		return "number"
	case wddx.Bool:
		return "boolean"
	case wddx.DateTime:
		return "dateTime"
	case wddx.Null:
		return "null"
	case wddx.Binary:
		return "binary"
	}
	return "unknown"
}

func runInfo(args []string, w io.Writer) int {
	rest, asJSON := extractBoolFlag(args, "json")
	if len(rest) != 1 {
		fmt.Fprintln(w, "usage: wddx info [--json] <file>")
		return 2
	}
	path := rest[0]
	if asJSON {
		return runInfoJSON(path, w)
	}
	p, err := wddx.ParseFile(path)
	if err != nil {
		fmt.Fprintln(w, "error:", err)
		return 1
	}
	fmt.Fprintln(w, "file:", path)
	fmt.Fprintln(w, "wddx version:", p.Version)
	fmt.Fprintln(w, "root:", describeValue(p.Root))
	qs := wddx.FindQueries(p.Root)
	if len(qs) == 0 {
		fmt.Fprintln(w, "queries: none")
		return 0
	}
	fmt.Fprintln(w, "queries:")
	for _, q := range qs {
		path := q.Path
		if path == "" {
			path = "(root)"
		}
		fmt.Fprintf(w, "  %-40s %d rows x %d cols\n", path, q.RS.RowCount, len(q.RS.Fields))
	}
	return 0
}

func runInfoJSON(path string, w io.Writer) int {
	p, err := wddx.ParseFile(path)
	if err != nil {
		b, _ := marshalJSON(errorDoc{Error: err.Error()})
		w.Write(b)
		return 1
	}
	doc := infoDoc{File: path, Version: p.Version, Root: rootKind(p.Root), Queries: []infoQuery{}}
	switch t := p.Root.(type) {
	case *wddx.Struct:
		n := t.Len()
		doc.RootKeys = &n
	case wddx.Array:
		n := len(t)
		doc.RootLen = &n
	case *wddx.Recordset:
		rows, cols := t.RowCount, len(t.Fields)
		doc.RootRows, doc.RootCols = &rows, &cols
	}
	for _, q := range wddx.FindQueries(p.Root) {
		doc.Queries = append(doc.Queries, infoQuery{Path: q.Path, Rows: q.RS.RowCount, Cols: len(q.RS.Fields)})
	}
	b, err := marshalJSON(doc)
	if err != nil {
		fmt.Fprintln(w, "error:", err)
		return 1
	}
	w.Write(b)
	return 0
}
