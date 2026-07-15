package export

import (
	"testing"
	"time"

	"wddx-tools/internal/wddx"
)

func TestCellString(t *testing.T) {
	cases := []struct {
		v    wddx.Value
		want string
	}{
		{wddx.String("a,b"), "a,b"},
		{wddx.Number(2.0), "2"},
		{wddx.Number(-12.456), "-12.456"},
		{wddx.Bool(true), "true"},
		{wddx.Null{}, ""},
		{wddx.DateTime{Time: time.Date(2007, 1, 3, 9, 5, 0, 0, time.UTC)}, "2007-01-03T09:05:00"},
	}
	for _, c := range cases {
		got, err := CellString(c.v)
		if err != nil || got != c.want {
			t.Errorf("CellString(%v) = %q %v, want %q", c.v, got, err, c.want)
		}
	}
	if _, err := CellString(wddx.Binary{1}); err == nil {
		t.Fatal("binary must error")
	}
}

func TestFormatDateTimeWithZone(t *testing.T) {
	dt := wddx.DateTime{
		Time:    time.Date(2007, 1, 3, 9, 5, 0, 0, time.FixedZone("", -8*3600)),
		HasZone: true,
	}
	if got := FormatDateTime(dt); got != "2007-01-03T09:05:00-08:00" {
		t.Fatalf("got %q", got)
	}
}
