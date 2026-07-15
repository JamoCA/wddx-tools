package export

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"wddx-tools/internal/wddx"
)

type Shape int

const (
	ShapeObjects Shape = iota // array of {field: value} objects
	ShapeCFQuery              // {"COLUMNS":[...],"DATA":[[...]]} like ACF serializeJSON
)

type JSONOptions struct {
	Shape  Shape
	Indent bool
}

// JSON renders any WDDX value. Struct key order is preserved, which is why
// this walks the tree itself instead of using encoding/json marshaling.
func JSON(v wddx.Value, o JSONOptions) ([]byte, error) {
	var b bytes.Buffer
	if err := writeJSON(&b, v, o.Shape); err != nil {
		return nil, err
	}
	if o.Indent {
		var out bytes.Buffer
		if err := json.Indent(&out, b.Bytes(), "", "\t"); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}
	return b.Bytes(), nil
}

func writeJSON(b *bytes.Buffer, v wddx.Value, shape Shape) error {
	switch t := v.(type) {
	case wddx.String:
		return writeJSONScalar(b, string(t))
	case wddx.Number:
		b.WriteString(FormatNumber(float64(t)))
		return nil
	case wddx.Bool:
		b.WriteString(fmt.Sprintf("%t", bool(t)))
		return nil
	case wddx.DateTime:
		return writeJSONScalar(b, FormatDateTime(t))
	case wddx.Null:
		b.WriteString("null")
		return nil
	case wddx.Binary:
		return writeJSONScalar(b, base64.StdEncoding.EncodeToString(t))
	case wddx.Array:
		b.WriteByte('[')
		for i, el := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeJSON(b, el, shape); err != nil {
				return err
			}
		}
		b.WriteByte(']')
		return nil
	case *wddx.Struct:
		b.WriteByte('{')
		for i, k := range t.Keys() {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeJSONScalar(b, k); err != nil {
				return err
			}
			b.WriteByte(':')
			child, _ := t.Get(k)
			if err := writeJSON(b, child, shape); err != nil {
				return err
			}
		}
		b.WriteByte('}')
		return nil
	case *wddx.Recordset:
		return writeJSONRecordset(b, t, shape)
	}
	return fmt.Errorf("cannot serialize %T to JSON", v)
}

func writeJSONScalar(b *bytes.Buffer, s string) error {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return err
	}
	// Encode appends a newline; remove it.
	b.Truncate(b.Len() - 1)
	return nil
}

func writeJSONRecordset(b *bytes.Buffer, rs *wddx.Recordset, shape Shape) error {
	if shape == ShapeCFQuery {
		b.WriteString(`{"COLUMNS":[`)
		for i, f := range rs.Fields {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeJSONScalar(b, f.Name); err != nil {
				return err
			}
		}
		b.WriteString(`],"DATA":[`)
		for r := 0; r < rs.RowCount; r++ {
			if r > 0 {
				b.WriteByte(',')
			}
			b.WriteByte('[')
			for c := range rs.Fields {
				if c > 0 {
					b.WriteByte(',')
				}
				if err := writeJSON(b, rs.Cell(r, c), shape); err != nil {
					return err
				}
			}
			b.WriteByte(']')
		}
		b.WriteString(`]}`)
		return nil
	}
	// ShapeObjects
	b.WriteByte('[')
	for r := 0; r < rs.RowCount; r++ {
		if r > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('{')
		for c, f := range rs.Fields {
			if c > 0 {
				b.WriteByte(',')
			}
			if err := writeJSONScalar(b, f.Name); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := writeJSON(b, rs.Cell(r, c), shape); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	}
	b.WriteByte(']')
	return nil
}
