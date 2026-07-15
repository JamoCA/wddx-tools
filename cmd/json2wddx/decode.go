package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"wddx-tools/internal/wddx"
)

// decodeJSON builds the wddx data model from JSON tokens, preserving object
// key order (encoding/json maps would lose it).
func decodeJSON(dec *json.Decoder) (wddx.Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return decodeToken(dec, tok)
}

func decodeToken(dec *json.Decoder, tok json.Token) (wddx.Value, error) {
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			st := wddx.NewStruct()
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key := keyTok.(string)
				valTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeToken(dec, valTok)
				if err != nil {
					return nil, err
				}
				st.Set(key, v)
			}
			if _, err := dec.Token(); err != nil { // consume }
				return nil, err
			}
			return st, nil
		case '[':
			var arr wddx.Array
			for dec.More() {
				valTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeToken(dec, valTok)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			if _, err := dec.Token(); err != nil { // consume ]
				return nil, err
			}
			if arr == nil {
				arr = wddx.Array{}
			}
			return arr, nil
		}
		return nil, fmt.Errorf("unexpected delimiter %v", t)
	case string:
		return wddx.String(t), nil
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return nil, err
		}
		return wddx.Number(f), nil
	case bool:
		return wddx.Bool(t), nil
	case nil:
		return wddx.Null{}, nil
	}
	return nil, fmt.Errorf("unexpected JSON token %T", tok)
}

// detectCFQuery recognizes {"COLUMNS":[...],"DATA":[[...]]} (case-insensitive
// keys, exactly two keys).
func detectCFQuery(v wddx.Value) (*wddx.Recordset, bool) {
	st, ok := v.(*wddx.Struct)
	if !ok || st.Len() != 2 {
		return nil, false
	}
	var cols, data wddx.Value
	for _, k := range st.Keys() {
		val, _ := st.Get(k)
		switch strings.ToUpper(k) {
		case "COLUMNS":
			cols = val
		case "DATA":
			data = val
		}
	}
	colArr, ok1 := cols.(wddx.Array)
	dataArr, ok2 := data.(wddx.Array)
	if !ok1 || !ok2 {
		return nil, false
	}
	rs := &wddx.Recordset{RowCount: len(dataArr)}
	for _, c := range colArr {
		name, ok := c.(wddx.String)
		if !ok {
			return nil, false
		}
		rs.Fields = append(rs.Fields, wddx.Field{Name: string(name), Type: "string"})
	}
	rs.Columns = make([][]wddx.Value, len(rs.Fields))
	for i := range rs.Columns {
		rs.Columns[i] = make([]wddx.Value, len(dataArr))
	}
	for r, rowV := range dataArr {
		row, ok := rowV.(wddx.Array)
		if !ok || len(row) != len(rs.Fields) {
			return nil, false
		}
		for c, cell := range row {
			rs.Columns[c][r] = cell
		}
	}
	return rs, true
}

// arrayToRecordset converts an array of flat structs with identical keys.
func arrayToRecordset(v wddx.Value) (*wddx.Recordset, error) {
	arr, ok := v.(wddx.Array)
	if !ok || len(arr) == 0 {
		return nil, fmt.Errorf("--recordset needs a non-empty JSON array of objects")
	}
	first, ok := arr[0].(*wddx.Struct)
	if !ok {
		return nil, fmt.Errorf("--recordset: array elements must be objects")
	}
	keys := first.Keys()
	rs := &wddx.Recordset{RowCount: len(arr)}
	for _, k := range keys {
		rs.Fields = append(rs.Fields, wddx.Field{Name: k, Type: "string"})
	}
	rs.Columns = make([][]wddx.Value, len(keys))
	for i := range rs.Columns {
		rs.Columns[i] = make([]wddx.Value, len(arr))
	}
	for r, el := range arr {
		st, ok := el.(*wddx.Struct)
		if !ok || st.Len() != len(keys) {
			return nil, fmt.Errorf("--recordset: row %d does not match first row's keys", r+1)
		}
		for c, k := range keys {
			cell, ok := st.Get(k)
			if !ok {
				return nil, fmt.Errorf("--recordset: row %d missing key %q", r+1, k)
			}
			switch cell.Kind() {
			case wddx.KindArray, wddx.KindStruct, wddx.KindRecordset:
				return nil, fmt.Errorf("--recordset: row %d key %q is not a scalar", r+1, k)
			}
			rs.Columns[c][r] = cell
		}
	}
	return rs, nil
}
