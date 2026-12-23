package cronx

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// parseQuartzField handles Quartz/Spring special day-of-month and day-of-week
// syntax: L, L-n, nW (day-of-month), and dowL, dow#n (day-of-week).
func parseQuartzField(raw, label string, min, max int, names map[string]int) (*field, bool, error) {
	upper := strings.ToUpper(strings.TrimSpace(raw))

	if label == "day of month" {
		if upper == "L" {
			return &field{label: label, min: min, max: max, lastDOM: true}, true, nil
		}
		if rest, ok := strings.CutPrefix(upper, "L-"); ok {
			off, err := strconv.Atoi(rest)
			if err != nil || off < 1 || off > 30 {
				return nil, true, fmt.Errorf("%s: invalid offset in %q (expected L-1..L-30)", label, raw)
			}
			return &field{label: label, min: min, max: max, lastDOM: true, lastDOMOffset: off}, true, nil
		}
		if numStr, ok := strings.CutSuffix(upper, "W"); ok && numStr != "" {
			day, err := strconv.Atoi(numStr)
			if err != nil || day < 1 || day > 31 {
				return nil, true, fmt.Errorf("%s: invalid weekday target in %q (expected 1W..31W)", label, raw)
			}
			return &field{label: label, min: min, max: max, nearestWDay: day}, true, nil
		}
	}

	if label == "day of week" {
		if numStr, ok := strings.CutSuffix(upper, "L"); ok && numStr != "" {
			dow, err := parseDOWSingle(numStr, names)
			if err != nil {
				return nil, true, fmt.Errorf("%s: invalid last weekday %q: %w", label, raw, err)
			}
			return &field{label: label, min: min, max: max, hasLastDOW: true, lastDOW: dow}, true, nil
		}
		if left, right, ok := strings.Cut(upper, "#"); ok {
			dow, err := parseDOWSingle(left, names)
			if err != nil {
				return nil, true, fmt.Errorf("%s: invalid weekday in %q: %w", label, raw, err)
			}
			nth, err := strconv.Atoi(right)
			if err != nil || nth < 1 || nth > 5 {
				return nil, true, fmt.Errorf("%s: invalid occurrence in %q (expected #1..#5)", label, raw)
			}
			return &field{label: label, min: min, max: max, nthDOW: dow, nthDOWOrd: nth}, true, nil
		}
	}

	return nil, false, nil
}

func parseDOWSingle(s string, names map[string]int) (int, error) {
	if names != nil {
		if n, ok := names[strings.ToUpper(s)]; ok {
			return n, nil
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 7 {
		return 0, fmt.Errorf("expected 0-7 or SUN-SAT, got %q", s)
	}
	if n == 7 {
		n = 0
	}
	return n, nil
}

func daysInMonth(year int, month time.Month, loc *time.Location) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day()
}

func matchDOM(f *field, t time.Time) bool {
	if f.lastDOM {
		last := daysInMonth(t.Year(), t.Month(), t.Location())
		target := last - f.lastDOMOffset
		return target >= 1 && t.Day() == target
	}
	if f.nearestWDay > 0 {
		last := daysInMonth(t.Year(), t.Month(), t.Location())
		if f.nearestWDay > last {
			return false
		}
		target := time.Date(t.Year(), t.Month(), f.nearestWDay, 0, 0, 0, 0, t.Location())
		day := f.nearestWDay
		switch target.Weekday() {
		case time.Saturday:
			if day == 1 {
				day = 3 // Monday
			} else {
				day-- // Friday
			}
		case time.Sunday:
			if day == last {
				day = last - 2 // Friday
			} else {
				day++ // Monday
			}
		}
		return t.Day() == day
	}
	return f.has(t.Day())
}

func matchDOW(f *field, t time.Time) bool {
	if f.hasLastDOW {
		if int(t.Weekday()) != f.lastDOW {
			return false
		}
		return t.Day()+7 > daysInMonth(t.Year(), t.Month(), t.Location())
	}
	if f.nthDOWOrd > 0 {
		if int(t.Weekday()) != f.nthDOW {
			return false
		}
		occurrence := (t.Day()-1)/7 + 1
		return occurrence == f.nthDOWOrd
	}
	return f.has(int(t.Weekday()))
}

func describeQuartz(f *field) string {
	switch {
	case f.lastDOM && f.lastDOMOffset == 0:
		return "last day of the month"
	case f.lastDOM:
		return fmt.Sprintf("%d day(s) before the last day of the month", f.lastDOMOffset)
	case f.nearestWDay > 0:
		return fmt.Sprintf("nearest weekday to day %d", f.nearestWDay)
	case f.hasLastDOW:
		return "last " + dowLabels[f.lastDOW] + " of the month"
	case f.nthDOWOrd > 0:
		return fmt.Sprintf("%s %s of the month", ordinal(f.nthDOWOrd), dowLabels[f.nthDOW])
	default:
		return ""
	}
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	default:
		return fmt.Sprintf("%dth", n)
	}
}
