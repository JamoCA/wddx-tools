package export

import (
	"bytes"
	"encoding/csv"
	"io"
	"strings"

	"wddx-tools/internal/wddx"
)

type CSVOptions struct {
	Delimiter rune
	BOM       bool
}

func CSV(rs *wddx.Recordset, w io.Writer, o CSVOptions) error {
	if o.BOM {
		if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
			return err
		}
	}

	writeRecord := func(fields []string) error {
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		cw.Comma = o.Delimiter
		if err := cw.Write(fields); err != nil {
			return err
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return err
		}
		output := buf.String()
		output = strings.TrimSuffix(output, "\n")
		if _, err := w.Write([]byte(output)); err != nil {
			return err
		}
		if _, err := w.Write([]byte("\r\n")); err != nil {
			return err
		}
		return nil
	}

	header := make([]string, len(rs.Fields))
	for i, f := range rs.Fields {
		header[i] = f.Name
	}
	if err := writeRecord(header); err != nil {
		return err
	}

	row := make([]string, len(rs.Fields))
	for r := 0; r < rs.RowCount; r++ {
		for c := range rs.Fields {
			s, err := CellString(rs.Cell(r, c))
			if err != nil {
				return err
			}
			row[c] = s
		}
		if err := writeRecord(row); err != nil {
			return err
		}
	}

	return nil
}
