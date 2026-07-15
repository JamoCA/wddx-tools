package render

import (
	_ "embed"

	"wddx-tools/internal/wddx"
)

//go:embed vendor/xlsx.full.min.js
var sheetJS string

// needsSheetJS reports whether the packet contains at least one recordset, in
// which case the preview inlines SheetJS for client-side XLSX export.
func needsSheetJS(root wddx.Value) bool {
	return len(wddx.FindQueries(root)) > 0
}
