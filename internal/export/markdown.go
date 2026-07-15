package export

import (
	"fmt"
	"io"
	"strings"

	"wddx-tools/internal/wddx"
)

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\r\n", "<br>")
	s = strings.ReplaceAll(s, "\n", "<br>")
	return s
}

func Markdown(rs *wddx.Recordset, w io.Writer) error {
	ew := &errWriter{w: w}
	names := make([]string, len(rs.Fields))
	seps := make([]string, len(rs.Fields))
	for i, f := range rs.Fields {
		names[i] = mdEscape(f.Name)
		seps[i] = "---"
	}
	fmt.Fprintf(ew, "| %s |\n", strings.Join(names, " | "))
	fmt.Fprintf(ew, "| %s |\n", strings.Join(seps, " | "))
	cells := make([]string, len(rs.Fields))
	for r := 0; r < rs.RowCount; r++ {
		for c := range rs.Fields {
			s, err := CellString(rs.Cell(r, c))
			if err != nil {
				return err
			}
			cells[c] = mdEscape(s)
		}
		fmt.Fprintf(ew, "| %s |\n", strings.Join(cells, " | "))
	}
	return ew.err
}
