package export

import (
	"fmt"
	"io"
	"strings"

	"wddx-tools/internal/wddx"
)

type Dialect string

const (
	DialectMSSQL Dialect = "mssql"
	DialectMySQL Dialect = "mysql"
	DialectANSI  Dialect = "ansi"
)

type SQLOptions struct {
	Dialect Dialect
	Table   string
}

func quoteIdent(d Dialect, name string) string {
	switch d {
	case DialectMSSQL:
		return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
	case DialectMySQL:
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	default:
		return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
}

func quoteString(d Dialect, s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	if d == DialectMySQL {
		s = strings.ReplaceAll(s, `\`, `\\`)
	}
	if d == DialectMSSQL {
		return "N'" + s + "'"
	}
	return "'" + s + "'"
}

func sqlLiteral(d Dialect, v wddx.Value) (string, error) {
	switch t := v.(type) {
	case wddx.Null:
		return "NULL", nil
	case wddx.String:
		return quoteString(d, string(t)), nil
	case wddx.Number:
		return FormatNumber(float64(t)), nil
	case wddx.Bool:
		if d == DialectANSI {
			if t {
				return "TRUE", nil
			}
			return "FALSE", nil
		}
		if t {
			return "1", nil
		}
		return "0", nil
	case wddx.DateTime:
		ts := t.Time.Format("2006-01-02 15:04:05")
		if d == DialectANSI {
			return "TIMESTAMP '" + ts + "'", nil
		}
		return "'" + ts + "'", nil
	case wddx.Binary:
		return "", ErrBinary
	}
	return "", fmt.Errorf("cannot render %T as SQL literal", v)
}

func SQL(rs *wddx.Recordset, w io.Writer, o SQLOptions) error {
	if o.Table == "" {
		o.Table = "wddx_export"
	}
	if o.Dialect == "" {
		o.Dialect = DialectMSSQL
	}
	cols := make([]string, len(rs.Fields))
	for i, f := range rs.Fields {
		cols[i] = quoteIdent(o.Dialect, f.Name)
	}
	prefix := fmt.Sprintf("INSERT INTO %s (%s) VALUES (", quoteIdent(o.Dialect, o.Table), strings.Join(cols, ", "))
	vals := make([]string, len(rs.Fields))
	for r := 0; r < rs.RowCount; r++ {
		for c := range rs.Fields {
			lit, err := sqlLiteral(o.Dialect, rs.Cell(r, c))
			if err != nil {
				return fmt.Errorf("row %d column %s: %w", r+1, rs.Fields[c].Name, err)
			}
			vals[c] = lit
		}
		if _, err := fmt.Fprintf(w, "%s%s);\n", prefix, strings.Join(vals, ", ")); err != nil {
			return err
		}
	}
	return nil
}
