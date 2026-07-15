package render

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strconv"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

type downloadPayload struct {
	Format   string
	Label    string
	Filename string
	DataURI  string
}

func dataURI(mime string, content []byte) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(content)
}

// nameFor builds a download filename: base, plus a dotted path segment for
// nested queries, plus a suffix (already including the extension).
func nameFor(base, path, suffix string) string {
	if path != "" {
		base = base + "." + path
	}
	return base + suffix
}

// queryPayloads produces one download payload per text export format for a
// recordset. XLSX is intentionally excluded (built client-side by SheetJS).
// A format whose export fails on a binary column is omitted.
func queryPayloads(rs *wddx.Recordset, srcBase, path string) []downloadPayload {
	var out []downloadPayload

	add := func(format, label, mime, suffix string, gen func(*bytes.Buffer) error) {
		var b bytes.Buffer
		if err := gen(&b); err != nil {
			return // omit formats that cannot represent this data (e.g. binary)
		}
		out = append(out, downloadPayload{
			Format:   format,
			Label:    label,
			Filename: nameFor(srcBase, path, suffix),
			DataURI:  dataURI(mime, b.Bytes()),
		})
	}

	csvMime := map[string]string{"csv": "text/csv", "tsv": "text/tab-separated-values", "psv": "text/plain", "ssv": "text/plain"}
	for _, f := range []struct{ fmt, label string }{{"csv", "CSV"}, {"tsv", "TSV"}, {"psv", "PSV"}, {"ssv", "SSV"}} {
		f := f
		add(f.fmt, f.label, csvMime[f.fmt], "."+f.fmt, func(b *bytes.Buffer) error {
			return export.CSV(rs, b, export.CSVOptions{Delimiter: export.Delimiters[f.fmt]})
		})
	}
	add("json", "JSON", "application/json", ".json", func(b *bytes.Buffer) error {
		out, err := export.JSON(rs, export.JSONOptions{Shape: export.ShapeObjects, Indent: true})
		if err == nil {
			b.Write(out)
		}
		return err
	})
	add("json", "JSON:cfquery", "application/json", ".cfquery.json", func(b *bytes.Buffer) error {
		out, err := export.JSON(rs, export.JSONOptions{Shape: export.ShapeCFQuery, Indent: true})
		if err == nil {
			b.Write(out)
		}
		return err
	})
	add("js", "JS", "text/javascript", ".js", func(b *bytes.Buffer) error {
		out, err := export.JS(rs, "data", export.JSONOptions{Shape: export.ShapeObjects})
		if err == nil {
			b.Write(out)
		}
		return err
	})
	for _, d := range []string{"mssql", "mysql", "ansi"} {
		d := d
		add("sql", "SQL:"+d, "application/sql", "."+d+".sql", func(b *bytes.Buffer) error {
			return export.SQL(rs, b, export.SQLOptions{Dialect: export.Dialect(d), Table: tableName(srcBase, path)})
		})
	}
	add("html", "HTML", "text/html", ".html", func(b *bytes.Buffer) error {
		return export.HTML(rs, b, tableName(srcBase, path))
	})
	add("md", "Markdown", "text/markdown", ".md", func(b *bytes.Buffer) error {
		return export.Markdown(rs, b)
	})
	return out
}

// tableName mirrors convertOne's SQL/HTML table default (source base name).
// path is intentionally ignored: nested queries use the source file's base
// name as the table name too, matching the CLI's convertOne, which has no
// per-query table name either. This is not an oversight.
func tableName(srcBase, path string) string {
	return srcBase
}

func packetJSONPayload(root wddx.Value, srcBase string) (downloadPayload, error) {
	b, err := export.JSON(root, export.JSONOptions{Shape: export.ShapeObjects, Indent: true})
	if err != nil {
		return downloadPayload{}, err
	}
	return downloadPayload{
		Format:   "json",
		Label:    "Export as JSON",
		Filename: srcBase + ".json",
		DataURI:  dataURI("application/json", b),
	}, nil
}

type queryData struct {
	Cols  []string `json:"cols"`
	Types []string `json:"types"`
	Rows  [][]any  `json:"rows"`
}

func columnType(rs *wddx.Recordset, col int) string {
	kind := "" // undetermined until a non-null cell is seen
	for r := 0; r < rs.RowCount; r++ {
		var k string
		switch rs.Cell(r, col).(type) {
		case wddx.Null:
			continue
		case wddx.Number:
			k = "number"
		case wddx.Bool:
			k = "boolean"
		case wddx.DateTime:
			k = "date"
		case wddx.Binary:
			k = "binary"
		default:
			k = "string"
		}
		if kind == "" {
			kind = k
		} else if kind != k {
			return "string" // mixed column: treat as text
		}
	}
	if kind == "" {
		return "string"
	}
	return kind
}

func cellValue(v wddx.Value) any {
	switch t := v.(type) {
	case wddx.Number:
		// json.Marshal of float64 matches FormatNumber for integral values via
		// the grid; but to keep the embedded literal identical to FormatNumber,
		// emit a json.RawMessage of FormatNumber's text.
		return json.RawMessage(export.FormatNumber(float64(t)))
	case wddx.Bool:
		return bool(t)
	case wddx.Null:
		return nil
	case wddx.DateTime:
		return export.FormatDateTime(t)
	case wddx.Binary:
		return "[binary, " + strconv.Itoa(len(t)) + " bytes]"
	case wddx.String:
		return string(t)
	}
	return nil
}

func queryDataJSON(rs *wddx.Recordset) ([]byte, error) {
	qd := queryData{
		Cols:  make([]string, len(rs.Fields)),
		Types: make([]string, len(rs.Fields)),
		Rows:  make([][]any, rs.RowCount),
	}
	for c, f := range rs.Fields {
		qd.Cols[c] = f.Name
		qd.Types[c] = columnType(rs, c)
	}
	for r := 0; r < rs.RowCount; r++ {
		row := make([]any, len(rs.Fields))
		for c := range rs.Fields {
			row[c] = cellValue(rs.Cell(r, c))
		}
		qd.Rows[r] = row
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	// HTML escaping stays ON here (the json.Encoder default), unlike the
	// byte-identical download payloads produced by queryPayloads and
	// packetJSONPayload above, because this JSON is embedded inside an
	// inline <script> element (see writeRecordset). The encoder escapes
	// the raw bytes <, >, and & into the six-character JSON escape
	// sequences u003c, u003e, and u0026 (each prefixed with a backslash) so
	// a cell value containing "</script>" cannot close the script element
	// and inject markup; JSON parsing is unaffected since the escaped form
	// decodes back to "<".
	if err := enc.Encode(qd); err != nil {
		return nil, err
	}
	// Encode appends a newline; drop it so it embeds cleanly in a JS literal.
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
