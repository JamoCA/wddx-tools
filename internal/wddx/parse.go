package wddx

import (
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const maxDepth = 64

// Packet is a parsed wddxPacket.
type Packet struct {
	Version string
	Root    Value
}

func ParseFile(path string) (*Packet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

func Parse(r io.Reader) (*Packet, error) {
	rr, err := decodeTransport(r)
	if err != nil {
		return nil, err
	}
	d := xml.NewDecoder(rr)
	d.CharsetReader = charsetReader
	p := &parser{d: d}
	return p.packet()
}

type parser struct {
	d     *xml.Decoder
	depth int
}

func (p *parser) errf(format string, a ...any) error {
	return fmt.Errorf("offset %d: %s", p.d.InputOffset(), fmt.Sprintf(format, a...))
}

// next returns the next token, rejecting DOCTYPE directives (XXE guard).
func (p *parser) next() (xml.Token, error) {
	tok, err := p.d.Token()
	if err != nil {
		return nil, err
	}
	if dir, ok := tok.(xml.Directive); ok {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(string(dir))), "DOCTYPE") {
			return nil, p.errf("DOCTYPE is not allowed")
		}
	}
	return tok, nil
}

// skip consumes tokens through the end of the current element, routing
// every token through next() so guards (DOCTYPE rejection) still apply.
func (p *parser) skip() error {
	depth := 1
	for depth > 0 {
		tok, err := p.next()
		if err != nil {
			return err
		}
		switch tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
	}
	return nil
}

// nextStart advances to the next StartElement, skipping whitespace, comments
// and processing instructions. Returns nil at the EndElement that closes the
// current level.
func (p *parser) nextStart() (*xml.StartElement, error) {
	for {
		tok, err := p.next()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return &t, nil
		case xml.EndElement:
			return nil, nil
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return nil, p.errf("unexpected text %q", strings.TrimSpace(string(t)))
			}
		}
	}
}

func (p *parser) packet() (*Packet, error) {
	root, err := p.nextStart()
	if err != nil || root == nil {
		return nil, fmt.Errorf("not a WDDX packet: no root element")
	}
	if root.Name.Local != "wddxPacket" {
		return nil, p.errf("root element is <%s>, want <wddxPacket>", root.Name.Local)
	}
	pk := &Packet{Version: attr(root, "version")}

	// header (optional content, skipped entirely)
	el, err := p.nextStart()
	if err != nil {
		return nil, err
	}
	if el != nil && el.Name.Local == "header" {
		if err := p.skip(); err != nil {
			return nil, err
		}
		if el, err = p.nextStart(); err != nil {
			return nil, err
		}
	}
	if el == nil || el.Name.Local != "data" {
		return nil, p.errf("expected <data> element")
	}
	valEl, err := p.nextStart()
	if err != nil {
		return nil, err
	}
	if valEl == nil {
		return nil, p.errf("<data> is empty")
	}
	v, err := p.value(valEl)
	if err != nil {
		return nil, err
	}
	pk.Root = v
	return pk, nil
}

func attr(el *xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// value parses one value element (cursor just consumed its StartElement)
// and consumes through its EndElement.
func (p *parser) value(el *xml.StartElement) (Value, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxDepth {
		return nil, p.errf("nesting exceeds %d levels", maxDepth)
	}
	switch el.Name.Local {
	case "string":
		return p.stringValue()
	case "number":
		txt, err := p.text()
		if err != nil {
			return nil, err
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(txt), 64)
		if err != nil {
			return nil, p.errf("invalid number %q", txt)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, p.errf("number %q is not a valid WDDX number", strings.TrimSpace(txt))
		}
		return Number(f), nil
	case "boolean":
		if err := p.skip(); err != nil {
			return nil, err
		}
		switch attr(el, "value") {
		case "true":
			return Bool(true), nil
		case "false":
			return Bool(false), nil
		}
		return nil, p.errf("boolean value must be true or false")
	case "dateTime":
		txt, err := p.text()
		if err != nil {
			return nil, err
		}
		dt, err := parseDateTime(txt)
		if err != nil {
			return nil, p.errf("%v", err)
		}
		return dt, nil
	case "null":
		if err := p.skip(); err != nil {
			return nil, err
		}
		return Null{}, nil
	case "binary":
		txt, err := p.text()
		if err != nil {
			return nil, err
		}
		clean := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
				return -1
			}
			return r
		}, txt)
		b, err := base64.StdEncoding.DecodeString(clean)
		if err != nil {
			return nil, p.errf("invalid base64 in <binary>: %v", err)
		}
		return Binary(b), nil
	case "array":
		return p.arrayValue()
	case "struct":
		return p.structValue()
	case "recordset":
		return p.recordsetValue(el)
	default:
		return nil, p.errf("unknown element <%s>", el.Name.Local)
	}
}

// stringValue concatenates text and <char code='XX'/> escapes until the
// closing </string>.
func (p *parser) stringValue() (Value, error) {
	var b strings.Builder
	for {
		tok, err := p.next()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.StartElement:
			if t.Name.Local != "char" {
				return nil, p.errf("unexpected <%s> inside <string>", t.Name.Local)
			}
			code, err := strconv.ParseUint(attr(&t, "code"), 16, 32)
			if err != nil {
				return nil, p.errf("invalid char code")
			}
			b.WriteRune(rune(code))
			if err := p.skip(); err != nil {
				return nil, err
			}
		case xml.EndElement:
			return String(b.String()), nil
		}
	}
}

// text reads the character content of a simple element through its end tag.
func (p *parser) text() (string, error) {
	var b strings.Builder
	for {
		tok, err := p.next()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			return b.String(), nil
		case xml.StartElement:
			return "", p.errf("unexpected <%s>", t.Name.Local)
		}
	}
}

func (p *parser) arrayValue() (Value, error) {
	var arr Array
	for {
		el, err := p.nextStart()
		if err != nil {
			return nil, err
		}
		if el == nil {
			return arr, nil // </array>
		}
		v, err := p.value(el)
		if err != nil {
			return nil, err
		}
		arr = append(arr, v)
	}
}

func (p *parser) structValue() (Value, error) {
	st := NewStruct()
	for {
		el, err := p.nextStart()
		if err != nil {
			return nil, err
		}
		if el == nil {
			return st, nil // </struct>
		}
		if el.Name.Local != "var" {
			return nil, p.errf("expected <var> inside <struct>, got <%s>", el.Name.Local)
		}
		name := attr(el, "name")
		valEl, err := p.nextStart()
		if err != nil {
			return nil, err
		}
		if valEl == nil {
			return nil, p.errf("<var name=%q> has no value", name)
		}
		v, err := p.value(valEl)
		if err != nil {
			return nil, err
		}
		st.Set(name, v)
		// consume </var>
		if end, err := p.nextStart(); err != nil {
			return nil, err
		} else if end != nil {
			return nil, p.errf("<var> must contain exactly one value")
		}
	}
}

func (p *parser) recordsetValue(el *xml.StartElement) (Value, error) {
	rowCount, err := strconv.Atoi(attr(el, "rowCount"))
	if err != nil || rowCount < 0 {
		return nil, p.errf("invalid rowCount %q", attr(el, "rowCount"))
	}
	names := strings.Split(attr(el, "fieldNames"), ",")
	rs := &Recordset{RowCount: rowCount}
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			rs.Fields = append(rs.Fields, Field{Name: n, Type: "string"})
		}
	}
	rs.Columns = make([][]Value, len(rs.Fields))

	for {
		fieldEl, err := p.nextStart()
		if err != nil {
			return nil, err
		}
		if fieldEl == nil { // </recordset>
			break
		}
		if fieldEl.Name.Local != "field" {
			return nil, p.errf("expected <field>, got <%s>", fieldEl.Name.Local)
		}
		name := attr(fieldEl, "name")
		i := rs.FieldIndex(name)
		if i == -1 {
			return nil, p.errf("<field name=%q> not in fieldNames", name)
		}
		if ftype := attr(fieldEl, "type"); ftype != "" {
			rs.Fields[i].Type = ftype
		}
		col := make([]Value, 0, rowCount)
		for {
			valEl, err := p.nextStart()
			if err != nil {
				return nil, err
			}
			if valEl == nil { // </field>
				break
			}
			v, err := p.value(valEl)
			if err != nil {
				return nil, err
			}
			col = append(col, v)
		}
		if len(col) != rowCount {
			return nil, p.errf("field %q has %d values, rowCount is %d", name, len(col), rowCount)
		}
		rs.Columns[i] = col
	}
	// Fields never delivered as <field> elements become all-null columns.
	for i := range rs.Columns {
		if rs.Columns[i] == nil {
			rs.Columns[i] = make([]Value, rowCount)
			for j := range rs.Columns[i] {
				rs.Columns[i][j] = Null{}
			}
		}
	}
	return rs, nil
}
