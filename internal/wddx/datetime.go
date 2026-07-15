package wddx

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// parseDateTime accepts full ISO 8601 plus ColdFusion's non-padded form,
// e.g. "2007-1-3T9:5:0-8:0". Fractional seconds are accepted and truncated
// to nanoseconds. Zone forms: none, "Z", "+HH:MM", "-H:M".
func parseDateTime(s string) (DateTime, error) {
	s = strings.TrimSpace(s)
	fail := func() (DateTime, error) {
		return DateTime{}, fmt.Errorf("invalid dateTime %q", s)
	}
	tPos := strings.IndexAny(s, "Tt")
	if tPos < 0 {
		return fail()
	}
	datePart, rest := s[:tPos], s[tPos+1:]

	// Split zone off the time part.
	zone := ""
	timePart := rest
	if i := strings.LastIndexAny(rest, "+-Zz"); i > 0 {
		timePart, zone = rest[:i], rest[i:]
	}

	dp := strings.Split(datePart, "-")
	if len(dp) != 3 {
		return fail()
	}
	year, e1 := strconv.Atoi(dp[0])
	month, e2 := strconv.Atoi(dp[1])
	day, e3 := strconv.Atoi(dp[2])

	frac := 0
	if i := strings.IndexByte(timePart, '.'); i >= 0 {
		f, err := strconv.ParseFloat("0"+timePart[i:], 64)
		if err != nil {
			return fail()
		}
		frac = int(f * 1e9)
		timePart = timePart[:i]
	}
	tp := strings.Split(timePart, ":")
	if len(tp) != 3 {
		return fail()
	}
	hour, e4 := strconv.Atoi(tp[0])
	min, e5 := strconv.Atoi(tp[1])
	sec, e6 := strconv.Atoi(tp[2])
	for _, e := range []error{e1, e2, e3, e4, e5, e6} {
		if e != nil {
			return fail()
		}
	}

	loc := time.UTC
	hasZone := false
	switch {
	case zone == "":
		// no zone marker
	case zone == "Z" || zone == "z":
		hasZone = true
	default:
		sign := 1
		if zone[0] == '-' {
			sign = -1
		}
		zp := strings.Split(zone[1:], ":")
		zh, err := strconv.Atoi(zp[0])
		if err != nil {
			return fail()
		}
		zm := 0
		if len(zp) > 1 {
			if zm, err = strconv.Atoi(zp[1]); err != nil {
				return fail()
			}
		}
		loc = time.FixedZone("", sign*(zh*3600+zm*60))
		hasZone = true
	}
	return DateTime{
		Time:    time.Date(year, time.Month(month), day, hour, min, sec, frac, loc),
		HasZone: hasZone,
	}, nil
}
