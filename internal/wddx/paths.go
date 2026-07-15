package wddx

import (
	"fmt"
	"strconv"
	"strings"
)

// QueryRef points at a recordset somewhere inside a packet. Path is a
// dot-path ("" for the root value itself): struct keys joined by ".",
// 1-based array indices as "[n]".
type QueryRef struct {
	Path string
	RS   *Recordset
}

// FindQueries returns every recordset in document order.
func FindQueries(v Value) []QueryRef {
	var out []QueryRef
	walk(v, "", &out)
	return out
}

func walk(v Value, path string, out *[]QueryRef) {
	switch t := v.(type) {
	case *Recordset:
		*out = append(*out, QueryRef{Path: path, RS: t})
	case *Struct:
		for _, k := range t.Keys() {
			child, _ := t.Get(k)
			p := k
			if path != "" {
				p = path + "." + k
			}
			walk(child, p, out)
		}
	case Array:
		for i, child := range t {
			walk(child, fmt.Sprintf("%s[%d]", path, i+1), out)
		}
	}
}

// Lookup resolves a dot-path against a value. Struct key matching is
// case-insensitive. Array indices are 1-based.
func Lookup(v Value, path string) (Value, error) {
	if path == "" {
		return v, nil
	}
	cur := v
	for _, seg := range strings.Split(path, ".") {
		key := seg
		var idxs []int
		for strings.HasSuffix(key, "]") {
			open := strings.LastIndexByte(key, '[')
			if open < 0 {
				return nil, fmt.Errorf("bad path segment %q", seg)
			}
			n, err := strconv.Atoi(key[open+1 : len(key)-1])
			if err != nil {
				return nil, fmt.Errorf("bad index in %q", seg)
			}
			idxs = append([]int{n}, idxs...)
			key = key[:open]
		}
		if key != "" {
			st, ok := cur.(*Struct)
			if !ok {
				return nil, fmt.Errorf("path %q: %q is not inside a struct", path, key)
			}
			var found Value
			for _, k := range st.Keys() {
				if strings.EqualFold(k, key) {
					found, _ = st.Get(k)
					break
				}
			}
			if found == nil {
				return nil, fmt.Errorf("path %q: key %q not found", path, key)
			}
			cur = found
		}
		for _, n := range idxs {
			arr, ok := cur.(Array)
			if !ok {
				return nil, fmt.Errorf("path %q: [%d] applied to non-array", path, n)
			}
			if n < 1 || n > len(arr) {
				return nil, fmt.Errorf("path %q: index %d out of range 1..%d", path, n, len(arr))
			}
			cur = arr[n-1]
		}
	}
	return cur, nil
}
