//go:build windows

package main

import (
	"strings"
	"sync"
	"unsafe"
)

const GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS = 0x0004
const GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT = 0x0002
const GET_MODULE_HANDLE_EX_FLAG_PIN = 0x0001

// pinAnchor only exists to have an address inside this module for pinning.
var pinAnchor byte

// init pins the DLL in memory so Total Commander's FreeLibrary (called when
// the lister window closes and right after the install-time detect-string
// probe) never unmaps it. A Go c-shared runtime cannot be unloaded: its
// threads keep running and crash the host process (silently, via the Go
// runtime's exit, so no crash dialog appears) once the image is gone.
// Pinning is Microsoft's documented pattern for exactly this case.
func init() {
	var hMod uintptr
	// The return value (and hMod) is intentionally unchecked: a pin failure
	// here is not recoverable from within DLL-load init (there is no good
	// fallback to run before the runtime is even initialized), and the
	// worst case simply degrades to the pre-fix behavior (unpinned DLL,
	// vulnerable to the FreeLibrary crash this function exists to prevent).
	pGetModuleHandleExW.Call(
		GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_PIN,
		uintptr(unsafe.Pointer(&pinAnchor)),
		uintptr(unsafe.Pointer(&hMod)))
}

var (
	cachedIniPath string
	iniPathOnce   sync.Once
)

// iniPath returns <dll-directory>\wddxtab.ini (csvtab convention).
func iniPath() string {
	iniPathOnce.Do(func() {
		var hMod uintptr
		pGetModuleHandleExW.Call(
			GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS|GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
			uintptr(unsafe.Pointer(&cachedIniPath)), // any address inside this module
			uintptr(unsafe.Pointer(&hMod)))
		buf := make([]uint16, 1024)
		pGetModuleFileNameW.Call(hMod, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		path := goStringFromWide(&buf[0])
		if dot := strings.LastIndexByte(path, '.'); dot >= 0 {
			path = path[:dot]
		}
		cachedIniPath = path + ".ini"
	})
	return cachedIniPath
}

func getSetting(key, def string) string {
	buf := make([]uint16, 512)
	n, _, _ := pGetPrivateProfileW.Call(
		uintptr(unsafe.Pointer(utf16Ptr("wddxtab"))),
		uintptr(unsafe.Pointer(utf16Ptr(key))),
		uintptr(unsafe.Pointer(utf16Ptr(def))),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
		uintptr(unsafe.Pointer(utf16Ptr(iniPath()))))
	_ = n
	return goStringFromWide(&buf[0])
}

func setSetting(key, value string) {
	pWritePrivateProfileW.Call(
		uintptr(unsafe.Pointer(utf16Ptr("wddxtab"))),
		uintptr(unsafe.Pointer(utf16Ptr(key))),
		uintptr(unsafe.Pointer(utf16Ptr(value))),
		uintptr(unsafe.Pointer(utf16Ptr(iniPath()))))
}
