package export

import (
	"io"

	"github.com/xuri/excelize/v2"
	"wddx-tools/internal/wddx"
)

func XLSX(rs *wddx.Recordset, w io.Writer) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	const sheet = "Data"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}

	boldID, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return err
	}
	for c, fld := range rs.Fields {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		if err := f.SetCellValue(sheet, cell, fld.Name); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, cell, cell, boldID); err != nil {
			return err
		}
	}
	for r := 0; r < rs.RowCount; r++ {
		for c := range rs.Fields {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			var val any
			switch t := rs.Cell(r, c).(type) {
			case wddx.Null:
				continue // leave empty
			case wddx.String:
				val = string(t)
			case wddx.Number:
				val = float64(t)
			case wddx.Bool:
				val = bool(t)
			case wddx.DateTime:
				val = t.Time
			case wddx.Binary:
				return ErrBinary
			default:
				s, err := CellString(t)
				if err != nil {
					return err
				}
				val = s
			}
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return err
			}
		}
	}
	return f.Write(w)
}
