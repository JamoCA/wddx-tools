//go:build windows

package main

import (
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"wddx-tools/internal/export"
	"wddx-tools/internal/gridmodel"
	"wddx-tools/internal/wddx"
)

const gridID = 101
const rowNumWidth = 50

var containerProcPtr = syscall.NewCallback(containerProc)

func containerProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	s := getState(hwnd)
	if s == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	}
	switch msg {
	case WM_SIZE:
		rc := clientRect(hwnd)
		child := s.gridWnd
		if child == 0 {
			child = s.treeWnd
		}
		if child != 0 {
			setWindowPos(child, 0, 0, int(rc.Right), int(rc.Bottom))
		}
	case WM_SETFOCUS:
		if s.gridWnd != 0 {
			pSetFocus.Call(s.gridWnd)
		} else if s.treeWnd != 0 {
			pSetFocus.Call(s.treeWnd)
		}
	case WM_NOTIFY:
		hdr := (*NMHDR)(unsafe.Pointer(lParam))
		switch {
		case hdr.HwndFrom == s.gridWnd && hdr.Code == LVN_COLUMNCLICK:
			nlv := (*NMLISTVIEW)(unsafe.Pointer(lParam))
			col := int(nlv.ISubItem)
			if col == 0 {
				break // the row-number column does not sort
			}
			s.grid.SetSort(col - 1) // ListView col -> data col
			populateGrid(s)
		case hdr.Code == NM_RCLICK:
			showExportMenu(s)
		case hdr.HwndFrom == s.treeWnd && hdr.Code == NM_DBLCLK:
			treeOpenSelectedQuery(s)
		case hdr.HwndFrom == s.gridWnd && hdr.Code == LVN_KEYDOWN:
			nk := (*NMLVKEYDOWN)(unsafe.Pointer(lParam))
			vkey := uintptr(nk.WVKey)
			ctrl, _, _ := pGetKeyState.Call(VK_CONTROL)
			switch {
			case vkey == 'C' && ctrl&0x8000 != 0:
				copySelection(s)
			case vkey == VK_BACK && s.fromTree:
				returnToTree(s)
			case isListerKey(vkey):
				forwardKeyToLister(s, vkey)
			}
		case hdr.HwndFrom == s.treeWnd && hdr.Code == TVN_KEYDOWN:
			nk := (*NMTVKEYDOWN)(unsafe.Pointer(lParam))
			if vkey := uintptr(nk.WVKey); isListerKey(vkey) {
				forwardKeyToLister(s, vkey)
			}
		}
	case WM_KEYDOWN:
		ctrl, _, _ := pGetKeyState.Call(VK_CONTROL)
		if wParam == 'C' && ctrl&0x8000 != 0 {
			copySelection(s)
			return 0
		}
		if wParam == VK_BACK && s.fromTree && s.gridWnd != 0 {
			returnToTree(s)
			return 0
		}
	}
	r, _, _ := pCallWindowProcW.Call(s.oldProc, hwnd, msg, wParam, lParam)
	return r
}

// isListerKey reports whether a key press should be handled by Total
// Commander's Lister rather than by our grid/tree control. Lister owns Escape
// (close), the function keys (F3 close, F7 search, etc.), so those must be
// forwarded to it; our focused child control would otherwise swallow them.
func isListerKey(vkey uintptr) bool {
	return vkey == VK_ESCAPE || (vkey >= VK_F1 && vkey <= VK_F12)
}

// forwardKeyToLister posts a key press to the parent Lister window so Total
// Commander can act on it. Posted (not sent) to avoid re-entering this
// notification handler; Lister processes it on its own message loop.
func forwardKeyToLister(s *viewState, vkey uintptr) {
	parent, _, _ := pGetParent.Call(s.hwnd)
	if parent != 0 {
		pPostMessageW.Call(parent, WM_KEYDOWN, vkey, 0)
	}
}

// returnToTree destroys the current query grid and rebuilds the tree view.
func returnToTree(s *viewState) {
	destroyWindow(s.gridWnd)
	s.gridWnd = 0
	s.currentQuery = -1
	s.fromTree = false
	buildTree(s)
}

func buildGrid(s *viewState) {
	if s.treeWnd != 0 {
		destroyWindow(s.treeWnd)
		s.treeWnd = 0
	}
	rc := clientRect(s.hwnd)
	s.gridWnd = createWindow("SysListView32", "",
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|LVS_REPORT|LVS_SHOWSELALWAYS,
		0, 0, int(rc.Right), int(rc.Bottom), s.hwnd, gridID)
	sendMessage(s.gridWnd, LVM_SETEXTENDEDLISTVIEWSTYLE, 0,
		LVS_EX_FULLROWSELECT|LVS_EX_GRIDLINES|LVS_EX_DOUBLEBUFFER)

	rs := s.queries[s.currentQuery].RS

	// Leading row-number column.
	rn := LVCOLUMNW{Mask: LVCF_TEXT | LVCF_WIDTH, Cx: rowNumWidth, PszText: utf16Ptr("#")}
	sendMessage(s.gridWnd, LVM_INSERTCOLUMNW, 0, uintptr(unsafe.Pointer(&rn)))

	s.grid = gridmodel.Grid{SortCol: -1, SortDir: 1}
	s.grid.Header = make([]string, len(rs.Fields))
	for i, f := range rs.Fields {
		s.grid.Header[i] = f.Name
		col := LVCOLUMNW{Mask: LVCF_TEXT | LVCF_WIDTH, Cx: 120, PszText: utf16Ptr(displayString(f.Name))}
		sendMessage(s.gridWnd, LVM_INSERTCOLUMNW, uintptr(i+1), uintptr(unsafe.Pointer(&col)))
	}
	s.grid.Cells = make([][]string, rs.RowCount)
	for r := 0; r < rs.RowCount; r++ {
		row := make([]string, len(rs.Fields))
		for c := range rs.Fields {
			v := rs.Cell(r, c)
			if bin, ok := v.(wddx.Binary); ok {
				row[c] = "[binary, " + strconv.Itoa(len(bin)) + " bytes]"
			} else if cs, err := export.CellString(v); err == nil {
				row[c] = displayString(cs)
			}
		}
		s.grid.Cells[r] = row
	}
	populateGrid(s)
	for i := range rs.Fields {
		sendMessage(s.gridWnd, LVM_SETCOLUMNWIDTH, uintptr(i+1), LVSCW_AUTOSIZE_USEHEADER)
	}
	pSetFocus.Call(s.gridWnd)
}

// populateGrid renders the current display order: row-number in column 0 and
// data cells in columns 1..N.
func populateGrid(s *viewState) {
	sendMessage(s.gridWnd, WM_SETREDRAW, 0, 0)
	sendMessage(s.gridWnd, LVM_DELETEALLITEMS, 0, 0)
	for i, rowIdx := range s.grid.Visible() {
		item := LVITEMW{Mask: LVIF_TEXT, IItem: int32(i), PszText: utf16Ptr(strconv.Itoa(i + 1))}
		sendMessage(s.gridWnd, LVM_INSERTITEMW, 0, uintptr(unsafe.Pointer(&item)))
		for c := 0; c < len(s.grid.Cells[rowIdx]); c++ {
			sub := LVITEMW{Mask: LVIF_TEXT, ISubItem: int32(c + 1), PszText: utf16Ptr(s.grid.Cells[rowIdx][c])}
			sendMessage(s.gridWnd, LVM_SETITEMTEXTW, uintptr(i), uintptr(unsafe.Pointer(&sub)))
		}
	}
	sendMessage(s.gridWnd, WM_SETREDRAW, 1, 0)
}

// copySelection copies the selected rows' data cells (excluding the row number)
// as tab-separated lines.
func copySelection(s *viewState) {
	if s.gridWnd == 0 {
		return
	}
	order := s.grid.Visible()
	var lines []string
	i := int(sendMessage(s.gridWnd, LVM_GETNEXTITEM, ^uintptr(0), LVNI_SELECTED))
	for i != -1 {
		if i >= 0 && i < len(order) {
			lines = append(lines, strings.Join(s.grid.Cells[order[i]], "\t"))
		}
		i = int(sendMessage(s.gridWnd, LVM_GETNEXTITEM, uintptr(i), LVNI_SELECTED))
	}
	if len(lines) > 0 {
		setClipboardText(s.hwnd, strings.Join(lines, "\r\n"))
	}
}

// WLX search parameter flags (lister API).
const (
	lcsFindFirst = 1
	lcsMatchCase = 2
	lcsBackwards = 8
)

var searchPos = map[uintptr]int{} // tree-mode search cursor, per window (searchTree)

// searchMatch applies lcsMatchCase semantics; shared with tree search.
func searchMatch(hay, needle string, param int) bool {
	if param&lcsMatchCase != 0 {
		return strings.Contains(hay, needle)
	}
	return strings.Contains(strings.ToLower(hay), strings.ToLower(needle))
}

// searchGrid implements the lister search API as a FILTER over the grid: it
// hides rows that do not match and renumbers. A search that matches nothing
// leaves the prior view unchanged and reports "Not found". In tree mode it
// delegates to searchTree (jump-to-match, unchanged).
func searchGrid(s *viewState, text string, param int) int {
	if s.gridWnd == 0 {
		if s.treeWnd != 0 {
			return searchTree(s, text, param)
		}
		return 0
	}
	prevFilter, prevCase := s.grid.Filter, s.grid.MatchCase
	s.grid.Filter = text
	s.grid.MatchCase = param&lcsMatchCase != 0
	if text != "" && len(s.grid.Visible()) == 0 {
		s.grid.Filter, s.grid.MatchCase = prevFilter, prevCase
		pMessageBoxW.Call(s.hwnd, uintptr(unsafe.Pointer(utf16Ptr(text))),
			uintptr(unsafe.Pointer(utf16Ptr("Not found:"))), 0)
		return 0
	}
	populateGrid(s)
	return 1
}
