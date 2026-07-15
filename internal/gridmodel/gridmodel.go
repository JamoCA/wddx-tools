// Package gridmodel holds the pure sort/filter/display-order logic shared by
// the browser preview grid and the Total Commander plugin grid. It operates on
// already-rendered display strings so it has no dependency on the WDDX value
// model or on Win32.
package gridmodel

import (
	"sort"
	"strconv"
	"strings"
)

type Grid struct {
	Header    []string
	Cells     [][]string // row-major display strings
	SortCol   int        // -1 = source order
	SortDir   int        // 1 ascending, -1 descending
	Filter    string     // empty = no filter
	MatchCase bool
}

// SetSort selects a sort column, toggling direction when it is already the
// active column.
func (g *Grid) SetSort(col int) {
	if g.SortCol == col {
		g.SortDir = -g.SortDir
		if g.SortDir == 0 {
			g.SortDir = 1
		}
		return
	}
	g.SortCol = col
	g.SortDir = 1
}

// matches reports whether any cell of the row satisfies the current filter.
func (g *Grid) matches(row int) bool {
	if g.Filter == "" {
		return true
	}
	for _, c := range g.Cells[row] {
		if g.MatchCase {
			if strings.Contains(c, g.Filter) {
				return true
			}
		} else if strings.Contains(strings.ToLower(c), strings.ToLower(g.Filter)) {
			return true
		}
	}
	return false
}

// Visible returns row indices into Cells in display order: filtered first,
// then stably sorted by SortCol/SortDir. A row's 1-based position in the
// returned slice is its display row number.
func (g *Grid) Visible() []int {
	idx := make([]int, 0, len(g.Cells))
	for i := range g.Cells {
		if g.matches(i) {
			idx = append(idx, i)
		}
	}
	if g.SortCol < 0 || g.SortCol >= len(g.Header) {
		return idx
	}
	col, dir := g.SortCol, g.SortDir
	// Decide the comparison basis once per sort, not per pair, so the
	// comparator is a valid strict weak ordering (transitive). A column is
	// "numeric" only if every cell being sorted parses as float64; empty
	// strings count as non-numeric so a column with blanks sorts as strings.
	numeric := true
	for _, i := range idx {
		v := g.Cells[i][col]
		if v == "" {
			numeric = false
			break
		}
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			numeric = false
			break
		}
	}
	sort.SliceStable(idx, func(a, b int) bool {
		x, y := g.Cells[idx[a]][col], g.Cells[idx[b]][col]
		if dir < 0 {
			// Swap operands for descending so equal rows stay stable rather
			// than reversing (negating "less" would break strict weak ordering).
			x, y = y, x
		}
		if numeric {
			nx, _ := strconv.ParseFloat(x, 64)
			ny, _ := strconv.ParseFloat(y, 64)
			return nx < ny
		}
		return strings.ToLower(x) < strings.ToLower(y)
	})
	return idx
}
