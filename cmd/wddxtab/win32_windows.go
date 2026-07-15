//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")

	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDestroyWindow        = user32.NewProc("DestroyWindow")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pCallWindowProcW      = user32.NewProc("CallWindowProcW")
	pSetWindowLongPtrW    = user32.NewProc("SetWindowLongPtrW")
	pSendMessageW         = user32.NewProc("SendMessageW")
	pPostMessageW         = user32.NewProc("PostMessageW")
	pGetParent            = user32.NewProc("GetParent")
	pSetWindowPos         = user32.NewProc("SetWindowPos")
	pGetClientRect        = user32.NewProc("GetClientRect")
	pShowWindow           = user32.NewProc("ShowWindow")
	pSetFocus             = user32.NewProc("SetFocus")
	pCreatePopupMenu      = user32.NewProc("CreatePopupMenu")
	pAppendMenuW          = user32.NewProc("AppendMenuW")
	pDestroyMenu          = user32.NewProc("DestroyMenu")
	pTrackPopupMenu       = user32.NewProc("TrackPopupMenu")
	pGetCursorPos         = user32.NewProc("GetCursorPos")
	pMessageBoxW          = user32.NewProc("MessageBoxW")
	pOpenClipboard        = user32.NewProc("OpenClipboard")
	pEmptyClipboard       = user32.NewProc("EmptyClipboard")
	pSetClipboardData     = user32.NewProc("SetClipboardData")
	pCloseClipboard       = user32.NewProc("CloseClipboard")
	pGetKeyState          = user32.NewProc("GetKeyState")
	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
	pGlobalAlloc          = kernel32.NewProc("GlobalAlloc")
	pGlobalLock           = kernel32.NewProc("GlobalLock")
	pGlobalUnlock         = kernel32.NewProc("GlobalUnlock")
	pGetModuleFileNameW   = kernel32.NewProc("GetModuleFileNameW")
	pGetModuleHandleExW   = kernel32.NewProc("GetModuleHandleExW")
	pGetPrivateProfileW   = kernel32.NewProc("GetPrivateProfileStringW")
	pWritePrivateProfileW = kernel32.NewProc("WritePrivateProfileStringW")
	pGetSaveFileNameW     = comdlg32.NewProc("GetSaveFileNameW")
)

const (
	WS_CHILD        = 0x40000000
	WS_VISIBLE      = 0x10000000
	WS_TABSTOP      = 0x00010000
	WS_BORDER       = 0x00800000
	GWLP_WNDPROC    = ^uintptr(3) // -4 as uintptr
	SWP_NOZORDER    = 0x0004
	SW_SHOW         = 5
	WM_SIZE         = 0x0005
	WM_SETFOCUS     = 0x0007
	WM_KEYDOWN      = 0x0100
	WM_NOTIFY       = 0x004E
	WM_SETREDRAW    = 0x000B
	WM_USER         = 0x0400
	VK_BACK         = 0x08
	VK_CONTROL      = 0x11
	VK_ESCAPE       = 0x1B
	VK_F1           = 0x70
	VK_F12          = 0x7B
	CF_UNICODETEXT  = 13
	GMEM_MOVEABLE   = 0x0002
	MF_STRING       = 0x0000
	MF_SEPARATOR    = 0x0800
	MF_POPUP        = 0x0010
	TPM_RETURNCMD   = 0x0100
	TPM_RIGHTBUTTON = 0x0002
	ICC_LISTVIEW    = 0x0001
	ICC_TREEVIEW    = 0x0002

	LVS_REPORT                   = 0x0001
	LVS_SHOWSELALWAYS            = 0x0008
	LVS_EX_FULLROWSELECT         = 0x0020
	LVS_EX_GRIDLINES             = 0x0001
	LVS_EX_DOUBLEBUFFER          = 0x00010000
	LVM_FIRST                    = 0x1000
	LVM_INSERTCOLUMNW            = LVM_FIRST + 97
	LVM_INSERTITEMW              = LVM_FIRST + 77
	LVM_SETITEMTEXTW             = LVM_FIRST + 116
	LVM_DELETEALLITEMS           = LVM_FIRST + 9
	LVM_SETEXTENDEDLISTVIEWSTYLE = LVM_FIRST + 54
	LVM_SETCOLUMNWIDTH           = LVM_FIRST + 30
	LVM_GETNEXTITEM              = LVM_FIRST + 12
	LVM_ENSUREVISIBLE            = LVM_FIRST + 19
	LVM_SETITEMSTATE             = LVM_FIRST + 43
	LVM_GETSELECTEDCOUNT         = LVM_FIRST + 50
	LVNI_SELECTED                = 0x0002
	LVIS_SELECTED                = 0x0002
	LVIS_FOCUSED                 = 0x0001
	LVIF_TEXT                    = 0x0001
	LVCF_TEXT                    = 0x0004
	LVCF_WIDTH                   = 0x0002
	LVSCW_AUTOSIZE_USEHEADER     = 0xFFFFFFFE   // -2 as a 32-bit lParam; a negative untyped const cannot convert to uintptr
	NM_RCLICK                    = ^uint32(4)   // NM_FIRST(0) - 5
	NM_DBLCLK                    = ^uint32(2)   // NM_FIRST(0) - 3
	LVN_COLUMNCLICK              = ^uint32(107) // LVN_FIRST(-100) - 8
	LVN_KEYDOWN                  = ^uint32(154) // LVN_FIRST(-100) - 55
	TVN_KEYDOWN                  = ^uint32(411) // TVN_FIRST(-400) - 12

	TVS_HASLINES      = 0x0002
	TVS_HASBUTTONS    = 0x0001
	TVS_LINESATROOT   = 0x0004
	TVS_SHOWSELALWAYS = 0x0020
	TVM_INSERTITEMW   = 0x1100 + 50
	TVM_GETNEXTITEM   = 0x1100 + 10
	TVM_GETITEMW      = 0x1100 + 62
	TVM_SELECTITEM    = 0x1100 + 11
	TVM_ENSUREVISIBLE = 0x1100 + 20
	TVGN_CARET        = 0x0009
	TVGN_ROOT         = 0x0000
	TVGN_CHILD        = 0x0004
	TVGN_NEXT         = 0x0001
	TVI_ROOT          = ^uintptr(0x0FFFF)
	TVI_LAST          = ^uintptr(0x0FFFD)
	TVIF_TEXT         = 0x0001
	TVIF_PARAM        = 0x0004
	TVIF_STATE        = 0x0008
	TVIF_CHILDREN     = 0x0040
	TVIS_EXPANDED     = 0x0020
)

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

// NMHDR matches the Win32 layout: code is UINT (4 bytes), not UINT_PTR.
// On amd64 Go pads the struct to 24 bytes, so NMLISTVIEW.IItem lands at
// offset 24, matching the real ABI.
type NMHDR struct {
	HwndFrom uintptr
	IdFrom   uintptr
	Code     uint32
}

type NMLISTVIEW struct {
	Hdr       NMHDR
	IItem     int32
	ISubItem  int32
	UNewState uint32
	UOldState uint32
	UChanged  uint32
	PtAction  POINT
	LParam    uintptr
}

// NMLVKEYDOWN matches the Win32 layout: WORD wVKey then UINT flags. On amd64
// Go's natural alignment already puts Flags at offset 28 (24-byte Hdr + 2-byte
// WVKey + 2 bytes padding to satisfy uint32 alignment), matching the C ABI.
type NMLVKEYDOWN struct {
	Hdr   NMHDR
	WVKey uint16
	Flags uint32
}

// NMTVKEYDOWN has the same layout as NMLVKEYDOWN (NMHDR, WORD wVKey, UINT
// flags): on amd64 WVKey lands at offset 24 and Flags at 28, matching the C ABI.
type NMTVKEYDOWN struct {
	Hdr   NMHDR
	WVKey uint16
	Flags uint32
}

// LVCOLUMNW and LVITEMW are intentionally truncated to the classic field
// set (no cxMin/cxDefault/cxIdeal, no group/tile extras beyond what is
// declared). They must be extended if extended mask flags are ever used.
type LVCOLUMNW struct {
	Mask       uint32
	Fmt        int32
	Cx         int32
	PszText    *uint16
	CchTextMax int32
	ISubItem   int32
	IImage     int32
	IOrder     int32
}

type LVITEMW struct {
	Mask       uint32
	IItem      int32
	ISubItem   int32
	State      uint32
	StateMask  uint32
	PszText    *uint16
	CchTextMax int32
	IImage     int32
	LParam     uintptr
	IIndent    int32
	IGroupID   int32
	CColumns   uint32
	PuColumns  uintptr
}

type TVITEMEXW struct {
	Mask           uint32
	HItem          uintptr
	State          uint32
	StateMask      uint32
	PszText        *uint16
	CchTextMax     int32
	IImage         int32
	ISelectedImage int32
	CChildren      int32
	LParam         uintptr
	IIntegral      int32
	UStateEx       uint32
	Hwnd           uintptr
	IExpandedImage int32
	IReserved      int32
}

type TVINSERTSTRUCTW struct {
	HParent      uintptr
	HInsertAfter uintptr
	Item         TVITEMEXW
}

type OPENFILENAMEW struct {
	LStructSize       uint32
	HwndOwner         uintptr
	HInstance         uintptr
	LpstrFilter       *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LpstrFile         *uint16
	NMaxFile          uint32
	LpstrFileTitle    *uint16
	NMaxFileTitle     uint32
	LpstrInitialDir   *uint16
	LpstrTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LpstrDefExt       *uint16
	LCustData         uintptr
	LpfnHook          uintptr
	LpTemplateName    *uint16
	PvReserved        uintptr
	DwReserved        uint32
	FlagsEx           uint32
}

// displayString replaces control characters (other than tab) with a space
// so cell/label text built from untrusted packet content cannot embed NUL
// or other control bytes into a Win32 text API.
func displayString(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' {
			return ' '
		}
		return r
	}, s)
}

func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		// s has an interior NUL, which UTF16PtrFromString refuses to encode;
		// retry with NULs stripped rather than propagate a nil pointer.
		p, _ = syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", " "))
	}
	return p
}

func goStringFromWide(p *uint16) string {
	if p == nil {
		return ""
	}
	var out []uint16
	for ptr := unsafe.Pointer(p); ; ptr = unsafe.Add(ptr, 2) {
		c := *(*uint16)(ptr)
		if c == 0 {
			break
		}
		out = append(out, c)
	}
	return syscall.UTF16ToString(out)
}

func sendMessage(hwnd, msg, wParam, lParam uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(hwnd, msg, wParam, lParam)
	return r
}

func createWindow(class, text string, style uintptr, x, y, w, h int, parent, id uintptr) uintptr {
	hwnd, _, _ := pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(utf16Ptr(class))),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		style, uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, id, 0, 0)
	return hwnd
}

func destroyWindow(hwnd uintptr) { pDestroyWindow.Call(hwnd) }

func setWindowPos(hwnd uintptr, x, y, w, h int) {
	pSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), SWP_NOZORDER)
}

func clientRect(hwnd uintptr) RECT {
	var rc RECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	return rc
}

// subclass swaps in a Go window procedure and returns the previous one.
func subclass(hwnd uintptr, proc uintptr) uintptr {
	prev, _, _ := pSetWindowLongPtrW.Call(hwnd, GWLP_WNDPROC, proc)
	return prev
}

func setClipboardText(hwnd uintptr, text string) {
	u, _ := syscall.UTF16FromString(text)
	n := uintptr(len(u) * 2)
	hMem, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE, n)
	ptr, _, _ := pGlobalLock.Call(hMem)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u)), u)
	pGlobalUnlock.Call(hMem)
	pOpenClipboard.Call(hwnd)
	pEmptyClipboard.Call()
	pSetClipboardData.Call(CF_UNICODETEXT, hMem)
	pCloseClipboard.Call()
}

func initCommonControls() {
	type initStruct struct {
		Size uint32
		ICC  uint32
	}
	ic := initStruct{Size: 8, ICC: ICC_LISTVIEW | ICC_TREEVIEW}
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&ic)))
}
