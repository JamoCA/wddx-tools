package export

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestXLSX(t *testing.T) {
	var b bytes.Buffer
	if err := XLSX(sampleRS(), &b); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(&b)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if got, _ := f.GetCellValue("Data", "A1"); got != "ID" {
		t.Fatalf("A1 = %q", got)
	}
	if got, _ := f.GetCellValue("Data", "B2"); got != "plain" {
		t.Fatalf("B2 = %q", got)
	}
	// Null cell stays empty.
	if got, _ := f.GetCellValue("Data", "B3"); got != "" {
		t.Fatalf("B3 = %q, want empty", got)
	}
	// Numbers are numeric, not text.
	if ct, _ := f.GetCellType("Data", "A2"); ct == excelize.CellTypeSharedString {
		t.Fatal("A2 should be numeric, got shared string")
	}
}
