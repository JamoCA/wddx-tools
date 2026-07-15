// Package export converts parsed WDDX values to output formats.
package export

import (
	"errors"
	"fmt"
	"strconv"

	"wddx-tools/internal/wddx"
)

var ErrBinary = errors.New("binary values cannot be exported to this format")

// Delimiters maps CSV-family format names to their column separator.
var Delimiters = map[string]rune{"csv": ',', "tsv": '\t', "psv": '|', "ssv": ';'}

// FormatNumber prints integral values without a trailing .0.
func FormatNumber(f float64) string {
	if f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// FormatDateTime keeps zone-less values zone-less.
func FormatDateTime(dt wddx.DateTime) string {
	if dt.HasZone {
		return dt.Time.Format("2006-01-02T15:04:05-07:00")
	}
	return dt.Time.Format("2006-01-02T15:04:05")
}

// CellString renders a scalar for tabular text formats. Null is "".
func CellString(v wddx.Value) (string, error) {
	switch t := v.(type) {
	case wddx.String:
		return string(t), nil
	case wddx.Number:
		return FormatNumber(float64(t)), nil
	case wddx.Bool:
		return strconv.FormatBool(bool(t)), nil
	case wddx.DateTime:
		return FormatDateTime(t), nil
	case wddx.Null:
		return "", nil
	case wddx.Binary:
		return "", ErrBinary
	}
	return "", fmt.Errorf("cannot render %T as a cell", v)
}
