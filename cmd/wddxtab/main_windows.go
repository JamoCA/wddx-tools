//go:build windows

// wddxtab is a Total Commander lister (WLX) plugin for WDDX files.
// Build: go build -buildmode=c-shared -o dist/wddxtab.wlx64 ./cmd/wddxtab
package main

/*
#include <stdint.h>
#include <stdlib.h>
#include <wchar.h>
*/
import "C"

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"unsafe"

	"wddx-tools/internal/gridmodel"
	"wddx-tools/internal/wddx"
)

type viewState struct {
	hwnd, gridWnd, treeWnd uintptr
	oldProc                uintptr
	srcPath                string
	packet                 *wddx.Packet
	queries                []wddx.QueryRef
	currentQuery           int // index into queries; -1 = tree mode
	fromTree               bool
	grid                   gridmodel.Grid
}

var (
	statesMu sync.Mutex
	states   = map[uintptr]*viewState{}
)

func getState(hwnd uintptr) *viewState {
	statesMu.Lock()
	defer statesMu.Unlock()
	return states[hwnd]
}

func setState(hwnd uintptr, s *viewState) {
	statesMu.Lock()
	defer statesMu.Unlock()
	states[hwnd] = s
}

func delState(hwnd uintptr) {
	statesMu.Lock()
	defer statesMu.Unlock()
	delete(states, hwnd)
}

//export ListGetDetectString
func ListGetDetectString(detect *C.char, maxlen C.int) {
	if maxlen <= 0 {
		return
	}
	s := getSetting("detect-string", `EXT="WDDX" | ([0]="<" & FIND("<wddxPacket"))`)
	buf := unsafe.Slice((*byte)(unsafe.Pointer(detect)), int(maxlen))
	n := copy(buf[:len(buf)-1], s)
	buf[n] = 0
}

//export ListSetDefaultParams
func ListSetDefaultParams(dps unsafe.Pointer) {
	// TC passes its default ini path here; we keep our own ini next to the
	// DLL instead (csvtab convention), so nothing to do.
}

//export ListLoadW
func ListLoadW(hLister C.uintptr_t, fileToLoad *C.wchar_t, showFlags C.int) C.uintptr_t {
	path := goStringFromWide((*uint16)(unsafe.Pointer(fileToLoad)))
	maxSize, _ := strconv.ParseInt(getSetting("max-file-size", "104857600"), 10, 64) // 100 MB
	if st, err := os.Stat(path); err != nil || st.Size() == 0 || (maxSize > 0 && st.Size() > maxSize) {
		return 0
	}
	packet, err := wddx.ParseFile(path)
	if err != nil {
		return 0 // decline: TC falls through to the next viewer
	}

	initCommonControls()
	container := createWindow("STATIC", "wddxtab", WS_CHILD, 0, 0, 100, 100, uintptr(hLister), 0)
	if container == 0 {
		return 0
	}
	s := &viewState{
		hwnd:         container,
		srcPath:      path,
		packet:       packet,
		queries:      wddx.FindQueries(packet.Root),
		currentQuery: -1,
	}
	setState(container, s)
	s.oldProc = subclass(container, containerProcPtr)

	if rs, ok := packet.Root.(*wddx.Recordset); ok && len(s.queries) > 0 && s.queries[0].RS == rs {
		s.currentQuery = 0
		buildGrid(s)
	} else {
		buildTree(s)
	}
	pShowWindow.Call(container, SW_SHOW)
	return C.uintptr_t(container)
}

//export ListLoad
func ListLoad(hLister C.uintptr_t, fileToLoad *C.char, showFlags C.int) C.uintptr_t {
	path := C.GoString(fileToLoad)
	u, err := syscallUTF16(path)
	if err != nil {
		return 0
	}
	return ListLoadW(hLister, (*C.wchar_t)(unsafe.Pointer(u)), showFlags)
}

func syscallUTF16(s string) (*uint16, error) {
	return utf16PtrErr(s)
}

func utf16PtrErr(s string) (*uint16, error) {
	p := utf16Ptr(s)
	if p == nil {
		return nil, fmt.Errorf("bad string")
	}
	return p, nil
}

//export ListCloseWindow
func ListCloseWindow(hwnd C.uintptr_t) {
	h := uintptr(hwnd)
	if s := getState(h); s != nil {
		saveViewSettings(s)
	}
	delState(h)
	delete(searchPos, h) // avoid leaking the per-window search cursor (grid_windows.go)
	destroyWindow(h)
}

//export ListSearchTextW
func ListSearchTextW(hwnd C.uintptr_t, searchString *C.wchar_t, searchParameter C.int) C.int {
	s := getState(uintptr(hwnd))
	if s == nil {
		return 0
	}
	return C.int(searchGrid(s, goStringFromWide((*uint16)(unsafe.Pointer(searchString))), int(searchParameter)))
}

//export ListSearchText
func ListSearchText(hwnd C.uintptr_t, searchString *C.char, searchParameter C.int) C.int {
	p := utf16Ptr(C.GoString(searchString))
	return ListSearchTextW(hwnd, (*C.wchar_t)(unsafe.Pointer(p)), searchParameter)
}

func main() {} // required for c-shared; never called
