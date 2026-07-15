package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

type convertOpts struct {
	Format, Shape, Var, Dialect, Table, Query, Out string
	BOM, Overwrite, JSON                           bool
}

var formatExt = map[string]string{
	"csv": ".csv", "tsv": ".tsv", "psv": ".psv", "ssv": ".ssv",
	"json": ".json", "js": ".js", "sql": ".sql",
	"html": ".html", "md": ".md", "xlsx": ".xlsx",
}

// splitArgs separates flag tokens from positional arguments so flags may
// appear before or after the input files. Value-consuming flags are:
// format, shape, var, dialect, table, query, out. Boolean flags (bom, overwrite)
// do not consume a value.
func splitArgs(args []string) (flagArgs, positional []string) {
	valueFlagNames := map[string]bool{
		"format": true, "shape": true, "var": true,
		"dialect": true, "table": true, "query": true, "out": true,
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}
		flagArgs = append(flagArgs, a)
		name := strings.TrimLeft(a, "-")
		// Check if this flag has an equals sign (--flag=value)
		if strings.Contains(name, "=") {
			continue
		}
		// If it's a value-consuming flag and not given as --flag=value,
		// consume the next token as its value
		if valueFlagNames[name] && i+1 < len(args) {
			i++
			flagArgs = append(flagArgs, args[i])
		}
	}
	return
}

func runConvert(args []string, w io.Writer) int {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(w)
	var o convertOpts
	fs.StringVar(&o.Format, "format", "", "output format: csv tsv psv ssv json js sql html md xlsx")
	fs.StringVar(&o.Shape, "shape", "objects", "JSON row shape: objects or cfquery")
	fs.StringVar(&o.Var, "var", "data", "JS variable name")
	fs.StringVar(&o.Dialect, "dialect", "mssql", "SQL dialect: mssql mysql ansi")
	fs.StringVar(&o.Table, "table", "", "SQL table name (default: source filename)")
	fs.StringVar(&o.Query, "query", "", "dot-path to a nested query")
	fs.StringVar(&o.Out, "out", "", "output file (single input) or directory")
	fs.BoolVar(&o.BOM, "bom", false, "prepend UTF-8 BOM to CSV-family output")
	fs.BoolVar(&o.Overwrite, "overwrite", false, "overwrite existing output files")
	fs.BoolVar(&o.JSON, "json", false, "emit a JSON result manifest to stdout")
	flagArgs, positional := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if _, ok := formatExt[o.Format]; !ok {
		fmt.Fprintf(w, "error: unknown or missing --format %q\n", o.Format)
		return 2
	}
	switch o.Dialect {
	case "mssql", "mysql", "ansi":
	default:
		fmt.Fprintf(w, "error: unknown --dialect %q (want mssql, mysql, or ansi)\n", o.Dialect)
		return 2
	}
	if !strings.EqualFold(o.Shape, "objects") && !strings.EqualFold(o.Shape, "cfquery") {
		fmt.Fprintf(w, "error: unknown --shape %q (want objects or cfquery)\n", o.Shape)
		return 2
	}
	inputs := expandInputs(positional)
	if len(inputs) == 0 {
		fmt.Fprintln(w, "error: no input files")
		return 2
	}
	if o.Out != "" && len(inputs) > 1 {
		if st, err := os.Stat(o.Out); err != nil || !st.IsDir() {
			fmt.Fprintln(w, "error: --out must be an existing directory for multiple inputs")
			return 2
		}
	}
	if o.JSON {
		man := convertManifest{Results: []convertResult{}}
		for _, in := range inputs {
			out, rows, err := convertOne(in, o)
			res := convertResult{In: in}
			if err != nil {
				man.Failed++
				res.Status = "error"
				res.Error = err.Error()
			} else {
				man.Converted++
				res.Status = "ok"
				res.Out = out
				res.Format = o.Format
				if rows >= 0 {
					r := rows
					res.Rows = &r
				}
			}
			man.Results = append(man.Results, res)
		}
		b, mErr := marshalJSON(man)
		if mErr != nil {
			fmt.Fprintln(w, "error:", mErr)
			return 1
		}
		w.Write(b)
		if man.Failed > 0 {
			return 1
		}
		return 0
	}

	converted, failed := 0, 0
	for _, in := range inputs {
		out, _, err := convertOne(in, o)
		if err != nil {
			failed++
			fmt.Fprintf(w, "FAIL %s: %v\n", in, err)
			continue
		}
		converted++
		fmt.Fprintf(w, "ok   %s -> %s\n", in, out)
	}
	fmt.Fprintf(w, "%d converted, %d failed\n", converted, failed)
	if failed > 0 {
		return 1
	}
	return 0
}

// expandInputs resolves globs and directories (*.wddx inside) to file paths.
func expandInputs(args []string) []string {
	var out []string
	for _, a := range args {
		if st, err := os.Stat(a); err == nil && st.IsDir() {
			m, _ := filepath.Glob(filepath.Join(a, "*.wddx"))
			out = append(out, m...)
			continue
		}
		if strings.ContainsAny(a, "*?[") {
			if m, _ := filepath.Glob(a); m != nil {
				out = append(out, m...)
				continue
			}
		}
		out = append(out, a)
	}
	return out
}

func convertOne(path string, o convertOpts) (string, int, error) {
	p, err := wddx.ParseFile(path)
	if err != nil {
		return "", -1, err
	}

	// Resolve the value to export.
	target := p.Root
	if o.Query != "" {
		if target, err = wddx.Lookup(p.Root, o.Query); err != nil {
			return "", -1, err
		}
	}

	rows := -1
	if r, ok := target.(*wddx.Recordset); ok {
		rows = r.RowCount
	}

	needsQuery := o.Format != "json" && o.Format != "js"
	rs, isRS := target.(*wddx.Recordset)
	if needsQuery && !isRS {
		qs := wddx.FindQueries(p.Root)
		if len(qs) == 0 {
			return "", -1, fmt.Errorf("format %s needs a query and the packet contains none", o.Format)
		}
		var paths []string
		for _, q := range qs {
			pp := q.Path
			if pp == "" {
				pp = "(root)"
			}
			paths = append(paths, pp)
		}
		return "", -1, fmt.Errorf("format %s needs a query; use --query with one of: %s",
			o.Format, strings.Join(paths, ", "))
	}

	outPath := outputPath(path, o)
	if !o.Overwrite {
		if _, err := os.Stat(outPath); err == nil {
			return "", -1, fmt.Errorf("%s exists; use --overwrite", outPath)
		}
	}
	f, err := os.Create(outPath)
	if err != nil {
		return "", -1, err
	}

	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	switch o.Format {
	case "csv", "tsv", "psv", "ssv":
		err = export.CSV(rs, f, export.CSVOptions{Delimiter: export.Delimiters[o.Format], BOM: o.BOM})
	case "sql":
		table := o.Table
		if table == "" {
			table = base
		}
		err = export.SQL(rs, f, export.SQLOptions{Dialect: export.Dialect(o.Dialect), Table: table})
	case "html":
		err = export.HTML(rs, f, base)
	case "md":
		err = export.Markdown(rs, f)
	case "xlsx":
		err = export.XLSX(rs, f)
	case "json":
		var b []byte
		b, err = export.JSON(target, export.JSONOptions{Shape: shapeOf(o.Shape), Indent: true})
		if err == nil {
			_, err = f.Write(b)
		}
	case "js":
		var b []byte
		b, err = export.JS(target, o.Var, export.JSONOptions{Shape: shapeOf(o.Shape)})
		if err == nil {
			_, err = f.Write(b)
		}
	}
	if err != nil {
		f.Close()
		os.Remove(outPath)
		return "", -1, err
	}
	if err := f.Close(); err != nil {
		os.Remove(outPath)
		return "", -1, err
	}
	return outPath, rows, nil
}

func shapeOf(s string) export.Shape {
	if strings.EqualFold(s, "cfquery") {
		return export.ShapeCFQuery
	}
	return export.ShapeObjects
}

func outputPath(in string, o convertOpts) string {
	name := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in)) + formatExt[o.Format]
	if o.Out == "" {
		return filepath.Join(filepath.Dir(in), name)
	}
	if st, err := os.Stat(o.Out); err == nil && st.IsDir() {
		return filepath.Join(o.Out, name)
	}
	return o.Out
}
