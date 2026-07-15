package gridmodel

import (
	"reflect"
	"testing"
)

func sample() *Grid {
	return &Grid{
		Header: []string{"n", "s"},
		Cells: [][]string{
			{"10", "banana"},
			{"2", "apple"},
			{"10", "cherry"},
		},
	}
}

func TestVisibleSourceOrder(t *testing.T) {
	g := sample()
	g.SortCol = -1
	if got := g.Visible(); !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Errorf("source order = %v", got)
	}
}

func TestVisibleNumericSortAsc(t *testing.T) {
	g := sample()
	g.SetSort(0) // column 0 ascending
	// numeric: 2 < 10; ties (both "10") keep source order (stable)
	if got := g.Visible(); !reflect.DeepEqual(got, []int{1, 0, 2}) {
		t.Errorf("numeric asc = %v, want [1 0 2]", got)
	}
}

func TestVisibleSortDescStable(t *testing.T) {
	g := sample()
	g.SetSort(0)
	g.SetSort(0) // toggle to descending
	// 10,10,2 descending; the two 10s keep source order (0 before 2)
	if got := g.Visible(); !reflect.DeepEqual(got, []int{0, 2, 1}) {
		t.Errorf("numeric desc = %v, want [0 2 1]", got)
	}
}

func TestVisibleStringSort(t *testing.T) {
	g := sample()
	g.SetSort(1) // apple, banana, cherry
	if got := g.Visible(); !reflect.DeepEqual(got, []int{1, 0, 2}) {
		t.Errorf("string asc = %v, want [1 0 2]", got)
	}
}

func TestVisibleFilterHidesNonMatching(t *testing.T) {
	g := sample()
	g.SortCol = -1
	g.Filter = "an" // matches "banana" (row 0) and... "apple"? no. only banana
	got := g.Visible()
	if !reflect.DeepEqual(got, []int{0}) {
		t.Errorf("filter 'an' = %v, want [0]", got)
	}
}

func TestVisibleFilterCaseInsensitiveByDefault(t *testing.T) {
	g := sample()
	g.SortCol = -1
	g.Filter = "APPLE"
	if got := g.Visible(); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("case-insensitive filter = %v, want [1]", got)
	}
}

func TestVisibleFilterMatchCase(t *testing.T) {
	g := sample()
	g.SortCol = -1
	g.Filter = "APPLE"
	g.MatchCase = true
	if got := g.Visible(); len(got) != 0 {
		t.Errorf("match-case filter should find nothing, got %v", got)
	}
}

func TestVisibleFilterThenSort(t *testing.T) {
	g := &Grid{
		Header: []string{"n"},
		Cells:  [][]string{{"3"}, {"1"}, {"2"}, {"x"}},
	}
	g.Filter = "" // all
	g.SetSort(0)
	// "x" makes the column non-numeric, so the whole column sorts as strings:
	// "1","2","3","x" -> indices [1 2 0 3]
	got := g.Visible()
	if !reflect.DeepEqual(got, []int{1, 2, 0, 3}) {
		t.Errorf("filter-then-sort = %v, want [1 2 0 3]", got)
	}
}

func TestVisibleMixedColumnIsTransitive(t *testing.T) {
	// Cells that would trigger a non-transitive per-pair comparator cycle:
	// less("9","10")=true (numeric), less("10","8a")=true (string),
	// less("8a","9")=true (string) -> 9 < 10 < 8a < 9. With a per-column
	// basis decided once, the column is not fully numeric ("8a" fails to
	// parse), so it must sort entirely as case-insensitive strings:
	// "10","2","8a","9" -> indices [1 3 2 0]
	g := &Grid{
		Header: []string{"n"},
		Cells:  [][]string{{"9"}, {"10"}, {"8a"}, {"2"}},
	}
	g.SetSort(0)
	got := g.Visible()
	if !reflect.DeepEqual(got, []int{1, 3, 2, 0}) {
		t.Errorf("mixed column sort = %v, want [1 3 2 0]", got)
	}
}

func TestSetSortToggle(t *testing.T) {
	g := sample()
	g.SetSort(0)
	if g.SortCol != 0 || g.SortDir != 1 {
		t.Fatalf("first SetSort -> col0 asc, got col=%d dir=%d", g.SortCol, g.SortDir)
	}
	g.SetSort(0)
	if g.SortDir != -1 {
		t.Fatalf("second SetSort same col -> desc, got dir=%d", g.SortDir)
	}
	g.SetSort(1)
	if g.SortCol != 1 || g.SortDir != 1 {
		t.Fatalf("SetSort new col -> asc, got col=%d dir=%d", g.SortCol, g.SortDir)
	}
}
