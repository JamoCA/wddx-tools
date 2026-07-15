// Package render produces the self-contained HTML preview page.
package render

import (
	"bytes"
	"fmt"
	"html"
	"path/filepath"
	"strconv"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

// pageBuilder accumulates the page body and the typed-data script, assigning a
// stable id to each query grid.
type pageBuilder struct {
	body bytes.Buffer // HTML body content
	data bytes.Buffer // JS: window.__WDDX_Q["qN"] = {...};
	base string       // source base name (no extension) for download filenames
	qn   int
}

func (pb *pageBuilder) nextID() string {
	pb.qn++
	return "q" + strconv.Itoa(pb.qn)
}

func Page(p *wddx.Packet, filename string) ([]byte, error) {
	base := filename[:len(filename)-len(filepath.Ext(filename))]
	pb := &pageBuilder{base: base}

	if _, isRS := p.Root.(*wddx.Recordset); !isRS {
		if pl, err := packetJSONPayload(p.Root, base); err == nil {
			pb.body.WriteString(`<div class="toolbar">`)
			writeDownload(&pb.body, pl)
			pb.body.WriteString("</div>\n")
		}
	}
	if err := pb.writeValue(p.Root, ""); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>%s</title>
<style>%s</style></head><body>
<h1>%s <small>(WDDX %s)</small></h1>
`, html.EscapeString(filename), pageCSS, html.EscapeString(filename), html.EscapeString(p.Version))
	out.Write(pb.body.Bytes())
	if needsSheetJS(p.Root) {
		out.WriteString("<script>")
		out.WriteString(sheetJS)
		out.WriteString("</script>\n")
	}
	out.WriteString("<script>\nwindow.__WDDX_Q={};\n")
	out.Write(pb.data.Bytes())
	out.WriteString(pageJS)
	out.WriteString("</script></body></html>")
	return out.Bytes(), nil
}

func (pb *pageBuilder) writeValue(v wddx.Value, path string) error {
	b := &pb.body
	switch t := v.(type) {
	case *wddx.Recordset:
		return pb.writeRecordset(t, path)
	case *wddx.Struct:
		fmt.Fprintf(b, "<details open><summary>struct (%d keys)</summary>\n", t.Len())
		for _, k := range t.Keys() {
			child, _ := t.Get(k)
			childPath := k
			if path != "" {
				childPath = path + "." + k
			}
			if isScalar(child) {
				fmt.Fprintf(b, `<div class="leaf">%s = %s</div>`+"\n",
					html.EscapeString(k), html.EscapeString(leafString(child)))
			} else {
				fmt.Fprintf(b, "<details open><summary>%s</summary>\n", html.EscapeString(k))
				if err := pb.writeValue(child, childPath); err != nil {
					return err
				}
				fmt.Fprint(b, "</details>\n")
			}
		}
		fmt.Fprint(b, "</details>\n")
	case wddx.Array:
		fmt.Fprintf(b, "<details open><summary>array (%d items)</summary>\n", len(t))
		for i, child := range t {
			childPath := fmt.Sprintf("%s[%d]", path, i+1)
			if isScalar(child) {
				fmt.Fprintf(b, `<div class="leaf">[%d] = %s</div>`+"\n", i+1, html.EscapeString(leafString(child)))
			} else {
				fmt.Fprintf(b, "<details open><summary>[%d]</summary>\n", i+1)
				if err := pb.writeValue(child, childPath); err != nil {
					return err
				}
				fmt.Fprint(b, "</details>\n")
			}
		}
		fmt.Fprint(b, "</details>\n")
	default:
		fmt.Fprintf(b, `<div class="leaf">%s</div>`+"\n", html.EscapeString(leafString(v)))
	}
	return nil
}

func (pb *pageBuilder) writeRecordset(rs *wddx.Recordset, path string) error {
	id := pb.nextID()

	// Typed data for the grid script and SheetJS.
	qd, err := queryDataJSON(rs)
	if err != nil {
		return err
	}
	fmt.Fprintf(&pb.data, "window.__WDDX_Q[%q]=%s;\n", id, qd)

	b := &pb.body
	fmt.Fprintf(b, `<div class="status">%d rows x %d cols</div>`+"\n", rs.RowCount, len(rs.Fields))

	// Download toolbar: baked data-URI links + client-side XLSX button.
	fmt.Fprint(b, `<div class="toolbar">`)
	for _, pl := range queryPayloads(rs, pb.base, path) {
		writeDownload(b, pl)
	}
	fmt.Fprintf(b, `<button class="xlsx" data-q="%s" data-name="%s">XLSX</button>`,
		id, html.EscapeString(nameFor(pb.base, path, ".xlsx")))
	fmt.Fprint(b, "</div>\n")

	// Filter box.
	fmt.Fprintf(b, `<input class="filter" data-q="%s" placeholder="filter rows...">`+"\n", id)

	// Scrollable grid with sticky header and a leading row-number column.
	fmt.Fprintf(b, `<div class="grid"><table data-q="%s"><thead><tr><th class="rownum">#</th>`, id)
	for _, f := range rs.Fields {
		fmt.Fprintf(b, "<th>%s</th>", html.EscapeString(f.Name))
	}
	fmt.Fprint(b, "</tr></thead><tbody>\n")
	for r := 0; r < rs.RowCount; r++ {
		fmt.Fprint(b, `<tr><td class="rownum"></td>`)
		for c := range rs.Fields {
			fmt.Fprintf(b, "<td>%s</td>", html.EscapeString(leafString(rs.Cell(r, c))))
		}
		fmt.Fprint(b, "</tr>\n")
	}
	fmt.Fprint(b, "</tbody></table></div>\n")
	return nil
}

func writeDownload(b *bytes.Buffer, pl downloadPayload) {
	fmt.Fprintf(b, `<a class="dl" download="%s" href="%s">%s</a>`,
		html.EscapeString(pl.Filename), pl.DataURI, html.EscapeString(pl.Label))
}

func isScalar(v wddx.Value) bool {
	switch v.Kind() {
	case wddx.KindArray, wddx.KindStruct, wddx.KindRecordset:
		return false
	}
	return true
}

func leafString(v wddx.Value) string {
	if bin, ok := v.(wddx.Binary); ok {
		return fmt.Sprintf("[binary, %d bytes]", len(bin))
	}
	if _, ok := v.(wddx.Null); ok {
		return "[null]"
	}
	s, err := export.CellString(v)
	if err != nil {
		return fmt.Sprintf("[%T]", v)
	}
	return s
}
