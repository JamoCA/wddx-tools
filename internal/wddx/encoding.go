package wddx

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// decodeTransport sniffs BOMs and returns a UTF-8 reader.
func decodeTransport(r io.Reader) (io.Reader, error) {
	br := bufio.NewReader(r)
	head, _ := br.Peek(3)
	switch {
	case len(head) >= 3 && head[0] == 0xEF && head[1] == 0xBB && head[2] == 0xBF:
		br.Discard(3)
		return br, nil
	case len(head) >= 2 && head[0] == 0xFF && head[1] == 0xFE:
		return utf16Reader(br, true)
	case len(head) >= 2 && head[0] == 0xFE && head[1] == 0xFF:
		return utf16Reader(br, false)
	}
	return br, nil
}

func utf16Reader(r io.Reader, littleEndian bool) (io.Reader, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = raw[2:] // BOM
	if len(raw)%2 != 0 {
		return nil, fmt.Errorf("odd-length UTF-16 input")
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		if littleEndian {
			u[i] = uint16(raw[i*2]) | uint16(raw[i*2+1])<<8
		} else {
			u[i] = uint16(raw[i*2])<<8 | uint16(raw[i*2+1])
		}
	}
	var b bytes.Buffer
	buf := make([]byte, 4)
	for _, rn := range utf16.Decode(u) {
		b.Write(buf[:utf8.EncodeRune(buf, rn)])
	}
	return &b, nil
}

// cp1252Extra maps 0x80-0x9F, where cp1252 differs from latin1.
var cp1252Extra = [32]rune{
	0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x8D, 0x017D, 0x8F,
	0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x9D, 0x017E, 0x0178,
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "utf8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "latin1", "windows-1252", "cp1252":
		raw, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		cp1252 := strings.Contains(strings.ToLower(charset), "1252")
		var b bytes.Buffer
		for _, c := range raw {
			r := rune(c)
			if cp1252 && c >= 0x80 && c <= 0x9F {
				r = cp1252Extra[c-0x80]
			}
			b.WriteRune(r)
		}
		return &b, nil
	}
	return nil, fmt.Errorf("unsupported encoding %q", charset)
}
