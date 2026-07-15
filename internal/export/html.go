package export

import (
	"fmt"
	"html"
	"io"

	"wddx-tools/internal/wddx"
)

// errWriter wraps an io.Writer and latches the first write error so
// callers can check once after a sequence of writes.
type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) Write(p []byte) (int, error) {
	if ew.err != nil {
		return 0, ew.err
	}
	n, err := ew.w.Write(p)
	ew.err = err
	return n, err
}

func HTML(rs *wddx.Recordset, w io.Writer, title string) error {
	ew := &errWriter{w: w}
	fmt.Fprintf(ew, `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
table { border-collapse: collapse; font-family: sans-serif; font-size: 14px; }
th, td { border: 1px solid #ccc; padding: 4px 8px; text-align: left; }
th { background: #f0f0f0; }
tr:nth-child(even) { background: #fafafa; }
</style>
</head>
<body>
<table>
<thead><tr>`, html.EscapeString(title))
	for _, f := range rs.Fields {
		fmt.Fprintf(ew, "<th>%s</th>", html.EscapeString(f.Name))
	}
	fmt.Fprint(ew, "</tr></thead>\n<tbody>\n")
	for r := 0; r < rs.RowCount; r++ {
		fmt.Fprint(ew, "<tr>")
		for c := range rs.Fields {
			s, err := CellString(rs.Cell(r, c))
			if err != nil {
				return err
			}
			fmt.Fprintf(ew, "<td>%s</td>", html.EscapeString(s))
		}
		fmt.Fprint(ew, "</tr>\n")
	}
	fmt.Fprint(ew, "</tbody>\n</table>\n</body>\n</html>\n")
	return ew.err
}
