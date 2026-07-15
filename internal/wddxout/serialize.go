// Package wddxout serializes the wddx data model back to WDDX 1.0 XML.
package wddxout

import (
	"encoding/base64"
	"fmt"
	"strings"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

func Serialize(v wddx.Value) (string, error) {
	var b strings.Builder
	b.WriteString("<wddxPacket version='1.0'><header/><data>")
	if err := writeValue(&b, v); err != nil {
		return "", err
	}
	b.WriteString("</data></wddxPacket>")
	return b.String(), nil
}

func escapeString(b *strings.Builder, s string) {
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r < 0x20:
			fmt.Fprintf(b, "<char code='%02x'/>", r)
		default:
			b.WriteRune(r)
		}
	}
}

func escapeAttr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	return s
}

func writeValue(b *strings.Builder, v wddx.Value) error {
	switch t := v.(type) {
	case wddx.String:
		b.WriteString("<string>")
		escapeString(b, string(t))
		b.WriteString("</string>")
	case wddx.Number:
		fmt.Fprintf(b, "<number>%s</number>", export.FormatNumber(float64(t)))
	case wddx.Bool:
		fmt.Fprintf(b, "<boolean value='%t'/>", bool(t))
	case wddx.DateTime:
		fmt.Fprintf(b, "<dateTime>%s</dateTime>", export.FormatDateTime(t))
	case wddx.Null:
		b.WriteString("<null/>")
	case wddx.Binary:
		enc := base64.StdEncoding.EncodeToString(t)
		fmt.Fprintf(b, "<binary length='%d'>%s</binary>", len(t), enc)
	case wddx.Array:
		fmt.Fprintf(b, "<array length='%d'>", len(t))
		for _, el := range t {
			if err := writeValue(b, el); err != nil {
				return err
			}
		}
		b.WriteString("</array>")
	case *wddx.Struct:
		b.WriteString("<struct>")
		for _, k := range t.Keys() {
			fmt.Fprintf(b, "<var name='%s'>", escapeAttr(k))
			child, _ := t.Get(k)
			if err := writeValue(b, child); err != nil {
				return err
			}
			b.WriteString("</var>")
		}
		b.WriteString("</struct>")
	case *wddx.Recordset:
		names := make([]string, len(t.Fields))
		for i, f := range t.Fields {
			names[i] = f.Name
		}
		fmt.Fprintf(b, "<recordset rowCount='%d' fieldNames='%s'>", t.RowCount, escapeAttr(strings.Join(names, ",")))
		for c, f := range t.Fields {
			if f.Type != "" && f.Type != "string" {
				fmt.Fprintf(b, "<field name='%s' type='%s'>", escapeAttr(f.Name), escapeAttr(f.Type))
			} else {
				fmt.Fprintf(b, "<field name='%s'>", escapeAttr(f.Name))
			}
			for r := 0; r < t.RowCount; r++ {
				if err := writeValue(b, t.Cell(r, c)); err != nil {
					return err
				}
			}
			b.WriteString("</field>")
		}
		b.WriteString("</recordset>")
	default:
		return fmt.Errorf("cannot serialize %T", v)
	}
	return nil
}
