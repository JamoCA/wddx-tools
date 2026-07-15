//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"wddx-tools/internal/export"
	"wddx-tools/internal/wddx"
)

const treeID = 102

// Menu command IDs. SQL and JSON get submenus.
const (
	idExportBase     = 5000 // + index into menuFormats
	idSQLMssql       = 5100
	idSQLMysql       = 5101
	idSQLAnsi        = 5102
	idJSONObjects    = 5110
	idJSONCFQuery    = 5111
	idExportRootJSON = 5120
)

var menuFormats = []struct{ Format, Label string }{
	{"csv", "CSV"}, {"tsv", "TSV"}, {"psv", "PSV"}, {"ssv", "SSV"},
	{"js", "JS"}, {"html", "HTML"}, {"md", "Markdown"}, {"xlsx", "XLSX"},
}

func buildTree(s *viewState) {
	if s.gridWnd != 0 {
		destroyWindow(s.gridWnd)
		s.gridWnd = 0
	}
	rc := clientRect(s.hwnd)
	s.treeWnd = createWindow("SysTreeView32", "",
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|TVS_HASLINES|TVS_HASBUTTONS|TVS_LINESATROOT|TVS_SHOWSELALWAYS,
		0, 0, int(rc.Right), int(rc.Bottom), s.hwnd, treeID)
	insertTreeValue(s, TVI_ROOT, "(root)", s.packet.Root, "")
	pSetFocus.Call(s.treeWnd)
}

// insertTreeItem adds one node. lParam: 1-based index into s.queries for
// recordset nodes, 0 otherwise.
func insertTreeItem(s *viewState, parent uintptr, label string, lParam uintptr, expanded bool) uintptr {
	item := TVINSERTSTRUCTW{HParent: parent, HInsertAfter: TVI_LAST}
	item.Item.Mask = TVIF_TEXT | TVIF_PARAM
	item.Item.PszText = utf16Ptr(label)
	item.Item.LParam = lParam
	if expanded {
		item.Item.Mask |= TVIF_STATE
		item.Item.State = TVIS_EXPANDED
		item.Item.StateMask = TVIS_EXPANDED
	}
	return sendMessage(s.treeWnd, TVM_INSERTITEMW, 0, uintptr(unsafe.Pointer(&item)))
}

func queryIndexForPath(s *viewState, path string) uintptr {
	for i, q := range s.queries {
		if q.Path == path {
			return uintptr(i + 1)
		}
	}
	return 0
}

func insertTreeValue(s *viewState, parent uintptr, label string, v wddx.Value, path string) {
	label = displayString(label)
	switch t := v.(type) {
	case *wddx.Recordset:
		text := fmt.Sprintf("%s - query: %d rows x %d cols (double-click to open)", label, t.RowCount, len(t.Fields))
		insertTreeItem(s, parent, text, queryIndexForPath(s, path), false)
	case *wddx.Struct:
		node := insertTreeItem(s, parent, fmt.Sprintf("%s - struct (%d keys)", label, t.Len()), 0, true)
		for _, k := range t.Keys() {
			child, _ := t.Get(k)
			childPath := k
			if path != "" {
				childPath = path + "." + k
			}
			insertTreeValue(s, node, k, child, childPath)
		}
	case wddx.Array:
		node := insertTreeItem(s, parent, fmt.Sprintf("%s - array (%d items)", label, len(t)), 0, true)
		for i, child := range t {
			insertTreeValue(s, node, fmt.Sprintf("[%d]", i+1), child, fmt.Sprintf("%s[%d]", path, i+1))
		}
	default:
		var text string
		if bin, ok := v.(wddx.Binary); ok {
			text = fmt.Sprintf("%s = [binary, %d bytes]", label, len(bin))
		} else if _, ok := v.(wddx.Null); ok {
			text = label + " = [null]"
		} else if cs, err := export.CellString(v); err == nil {
			cs = displayString(cs)
			if len(cs) > 200 {
				cs = cs[:200] + "..."
			}
			text = label + " = " + cs
		} else {
			text = label
		}
		insertTreeItem(s, parent, text, 0, false)
	}
}

// treeOpenSelectedQuery swaps to the grid when a query node is double-clicked.
func treeOpenSelectedQuery(s *viewState) {
	hItem := sendMessage(s.treeWnd, TVM_GETNEXTITEM, TVGN_CARET, 0)
	if hItem == 0 {
		return
	}
	item := TVITEMEXW{Mask: TVIF_PARAM, HItem: hItem}
	sendMessage(s.treeWnd, TVM_GETITEMW, 0, uintptr(unsafe.Pointer(&item)))
	if item.LParam == 0 {
		return
	}
	s.currentQuery = int(item.LParam) - 1
	s.fromTree = true
	destroyWindow(s.treeWnd)
	s.treeWnd = 0
	buildGrid(s)
}

// treeItems returns every node handle in the tree, in pre-order (depth-first,
// parent before children, siblings in insertion order).
func treeItems(s *viewState) []uintptr {
	var items []uintptr
	var walk func(h uintptr)
	walk = func(h uintptr) {
		for h != 0 {
			items = append(items, h)
			if child := sendMessage(s.treeWnd, TVM_GETNEXTITEM, TVGN_CHILD, h); child != 0 {
				walk(child)
			}
			h = sendMessage(s.treeWnd, TVM_GETNEXTITEM, TVGN_NEXT, h)
		}
	}
	root := sendMessage(s.treeWnd, TVM_GETNEXTITEM, TVGN_ROOT, 0)
	walk(root)
	return items
}

// treeItemLabel reads back the display text of one tree node.
func treeItemLabel(s *viewState, h uintptr) string {
	buf := make([]uint16, 512)
	item := TVITEMEXW{Mask: TVIF_TEXT, HItem: h, PszText: &buf[0], CchTextMax: int32(len(buf))}
	sendMessage(s.treeWnd, TVM_GETITEMW, 0, uintptr(unsafe.Pointer(&item)))
	return goStringFromWide(&buf[0])
}

// searchTree implements the lister search API against tree node labels,
// since a tree-mode view has no grid to search. It mirrors searchGrid's
// cursor and match semantics using the item's position in visit order.
func searchTree(s *viewState, text string, param int) int {
	items := treeItems(s)
	if len(items) == 0 {
		return 0
	}
	start := searchPos[s.hwnd]
	if param&lcsFindFirst != 0 {
		start = 0
		if param&lcsBackwards != 0 {
			start = len(items) - 1
		}
	}
	step := 1
	if param&lcsBackwards != 0 {
		step = -1
	}
	for i := start; i >= 0 && i < len(items); i += step {
		if searchMatch(treeItemLabel(s, items[i]), text, param) {
			sendMessage(s.treeWnd, TVM_ENSUREVISIBLE, 0, items[i])
			sendMessage(s.treeWnd, TVM_SELECTITEM, TVGN_CARET, items[i])
			searchPos[s.hwnd] = i + step
			return 1
		}
	}
	pMessageBoxW.Call(s.hwnd, uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(unsafe.Pointer(utf16Ptr("Not found:"))), 0)
	return 0
}

func showExportMenu(s *viewState) {
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu)

	if s.currentQuery >= 0 {
		for i, f := range menuFormats {
			pAppendMenuW.Call(menu, MF_STRING, uintptr(idExportBase+i),
				uintptr(unsafe.Pointer(utf16Ptr("Export query as "+f.Label))))
		}
		sqlMenu, _, _ := pCreatePopupMenu.Call()
		pAppendMenuW.Call(sqlMenu, MF_STRING, idSQLMssql, uintptr(unsafe.Pointer(utf16Ptr("mssql"))))
		pAppendMenuW.Call(sqlMenu, MF_STRING, idSQLMysql, uintptr(unsafe.Pointer(utf16Ptr("mysql"))))
		pAppendMenuW.Call(sqlMenu, MF_STRING, idSQLAnsi, uintptr(unsafe.Pointer(utf16Ptr("ansi"))))
		pAppendMenuW.Call(menu, MF_POPUP, sqlMenu, uintptr(unsafe.Pointer(utf16Ptr("Export query as SQL"))))
		jsonMenu, _, _ := pCreatePopupMenu.Call()
		pAppendMenuW.Call(jsonMenu, MF_STRING, idJSONObjects, uintptr(unsafe.Pointer(utf16Ptr("objects"))))
		pAppendMenuW.Call(jsonMenu, MF_STRING, idJSONCFQuery, uintptr(unsafe.Pointer(utf16Ptr("cfquery"))))
		pAppendMenuW.Call(menu, MF_POPUP, jsonMenu, uintptr(unsafe.Pointer(utf16Ptr("Export query as JSON"))))
	} else {
		pAppendMenuW.Call(menu, MF_STRING, idExportRootJSON, uintptr(unsafe.Pointer(utf16Ptr("Export as JSON"))))
	}

	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, TPM_RETURNCMD|TPM_RIGHTBUTTON,
		uintptr(pt.X), uintptr(pt.Y), 0, s.hwnd, 0)
	if cmd == 0 {
		return
	}
	runExport(s, int(cmd))
}

func runExport(s *viewState, cmd int) {
	format, dialect, shape := "", getSetting("dialect", "mssql"), getSetting("shape", "objects")
	switch {
	case cmd >= idExportBase && cmd < idExportBase+len(menuFormats):
		format = menuFormats[cmd-idExportBase].Format
	case cmd == idSQLMssql, cmd == idSQLMysql, cmd == idSQLAnsi:
		format = "sql"
		dialect = []string{"mssql", "mysql", "ansi"}[cmd-idSQLMssql]
		setSetting("dialect", dialect)
	case cmd == idJSONObjects, cmd == idJSONCFQuery:
		format = "json"
		shape = []string{"objects", "cfquery"}[cmd-idJSONObjects]
		setSetting("shape", shape)
	case cmd == idExportRootJSON:
		format = "json"
	default:
		return
	}

	ext := map[string]string{
		"csv": ".csv", "tsv": ".tsv", "psv": ".psv", "ssv": ".ssv",
		"json": ".json", "js": ".js", "sql": ".sql", "html": ".html",
		"md": ".md", "xlsx": ".xlsx",
	}[format]
	base := strings.TrimSuffix(s.srcPath, filepath.Ext(s.srcPath))
	outPath := base + ext
	if _, err := os.Stat(outPath); err == nil {
		// Target exists: ask where to save instead of overwriting.
		outPath = saveFileDialog(s.hwnd, filepath.Base(outPath), ext)
		if outPath == "" {
			return
		}
	}
	if err := writeExport(s, format, dialect, shape, outPath); err != nil {
		pMessageBoxW.Call(s.hwnd, uintptr(unsafe.Pointer(utf16Ptr(err.Error()))),
			uintptr(unsafe.Pointer(utf16Ptr("Export failed"))), 0x10)
		return
	}
	pMessageBoxW.Call(s.hwnd, uintptr(unsafe.Pointer(utf16Ptr("Saved to "+outPath))),
		uintptr(unsafe.Pointer(utf16Ptr("wddxtab"))), 0x40)
}

func writeExport(s *viewState, format, dialect, shape, outPath string) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}

	// json on a non-query view exports the whole packet root; shape is
	// meaningless there (only a *wddx.Recordset shape varies).
	if format == "json" && s.currentQuery < 0 {
		var b []byte
		b, err = export.JSON(s.packet.Root, export.JSONOptions{Indent: true})
		if err == nil {
			_, err = f.Write(b)
		}
	} else {
		sh := export.ShapeObjects
		if shape == "cfquery" {
			sh = export.ShapeCFQuery
		}
		rs := s.queries[s.currentQuery].RS
		table := strings.TrimSuffix(filepath.Base(s.srcPath), filepath.Ext(s.srcPath))
		switch format {
		case "csv", "tsv", "psv", "ssv":
			err = export.CSV(rs, f, export.CSVOptions{Delimiter: export.Delimiters[format]})
		case "sql":
			err = export.SQL(rs, f, export.SQLOptions{Dialect: export.Dialect(dialect), Table: table})
		case "html":
			err = export.HTML(rs, f, table)
		case "md":
			err = export.Markdown(rs, f)
		case "xlsx":
			err = export.XLSX(rs, f)
		case "json":
			var b []byte
			b, err = export.JSON(rs, export.JSONOptions{Shape: sh, Indent: true})
			if err == nil {
				_, err = f.Write(b)
			}
		case "js":
			var b []byte
			b, err = export.JS(rs, "data", export.JSONOptions{Shape: sh})
			if err == nil {
				_, err = f.Write(b)
			}
		default:
			err = fmt.Errorf("unknown format %q", format)
		}
	}

	if err != nil {
		f.Close()
		os.Remove(outPath)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(outPath)
		return err
	}
	return nil
}

const (
	ofnOverwritePrompt = 0x0002
	ofnPathMustExist   = 0x0800
)

func saveFileDialog(owner uintptr, suggested, ext string) string {
	buf := make([]uint16, 1024)
	copy(buf, utf16Slice(suggested))
	ofn := OPENFILENAMEW{
		HwndOwner:   owner,
		LpstrFile:   &buf[0],
		NMaxFile:    uint32(len(buf)),
		LpstrDefExt: utf16Ptr(strings.TrimPrefix(ext, ".")),
		Flags:       ofnOverwritePrompt | ofnPathMustExist,
	}
	ofn.LStructSize = uint32(unsafe.Sizeof(ofn))
	ok, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		return ""
	}
	return goStringFromWide(&buf[0])
}

func utf16Slice(s string) []uint16 {
	u, _ := syscall.UTF16FromString(s) // len(s) counts bytes, not UTF-16 units, so convert properly
	return u
}

func saveViewSettings(s *viewState) {
	// dialect and shape are persisted at selection time in runExport;
	// nothing else to save yet.
}
