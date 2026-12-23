package cronx

import (
	"testing"
	"time"
)

func TestQuartzModifiers(t *testing.T) {
	loc := time.UTC
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)

	// Last day of month: Jan 31, Feb 28 (2026 not leap), Mar 31.
	sLast, err := Parse("0 0 L * *", loc)
	if err != nil {
		t.Fatalf("Parse L: %v", err)
	}
	runs, err := sLast.Next(from, 3)
	if err != nil {
		t.Fatalf("Next L: %v", err)
	}
	wantDates := []string{"2026-01-31", "2026-02-28", "2026-03-31"}
	for i, want := range wantDates {
		if got := runs[i].Format("2006-01-02"); got != want {
			t.Errorf("L run %d = %s, want %s", i, got, want)
		}
	}

	// L-2: 2 days before end of Jan -> Jan 29.
	sLastOff, err := Parse("0 9 L-2 * *", loc)
	if err != nil {
		t.Fatalf("Parse L-2: %v", err)
	}
	rOff, err := sLastOff.Next(from, 1)
	if err != nil || rOff[0].Format("2006-01-02") != "2026-01-29" {
		t.Errorf("L-2 run = %v, err=%v, want 2026-01-29", rOff, err)
	}

	// Nearest weekday: Feb 15 2026 is Sunday -> nearest weekday is Monday Feb 16.
	sW, err := Parse("0 9 15W 2 *", loc)
	if err != nil {
		t.Fatalf("Parse 15W: %v", err)
	}
	rW, err := sW.Next(from, 1)
	if err != nil || rW[0].Format("2006-01-02") != "2026-02-16" {
		t.Errorf("15W run = %v, err=%v, want 2026-02-16", rW, err)
	}

	// Last Friday of Jan 2026: Jan 30, 2026.
	sLastFri, err := Parse("0 18 ? * 5L", loc)
	if err != nil {
		t.Fatalf("Parse 5L: %v", err)
	}
	rFri, err := sLastFri.Next(from, 1)
	if err != nil || rFri[0].Format("2006-01-02") != "2026-01-30" {
		t.Errorf("5L run = %v, err=%v, want 2026-01-30", rFri, err)
	}

	// 3rd Monday of Jan 2026: Jan 19, 2026.
	sNth, err := Parse("0 10 ? * MON#3", loc)
	if err != nil {
		t.Fatalf("Parse MON#3: %v", err)
	}
	rNth, err := sNth.Next(from, 1)
	if err != nil || rNth[0].Format("2006-01-02") != "2026-01-19" {
		t.Errorf("MON#3 run = %v, err=%v, want 2026-01-19", rNth, err)
	}

	// 7-field Quartz with year.
	sYear, err := Parse("0 0 12 1 1 ? 2027", loc)
	if err != nil {
		t.Fatalf("Parse 7-field: %v", err)
	}
	rYr, err := sYear.Next(from, 1)
	if err != nil || rYr[0].Format("2006-01-02T15:04:05") != "2027-01-01T12:00:00" {
		t.Errorf("7-field run = %v, err=%v", rYr, err)
	}
}

func TestFindOverlaps(t *testing.T) {
	loc := time.UTC
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)

	// */15 and */20 collide every 60 minutes (:00) -> 24 times in 24h.
	rep, err := FindOverlaps([]string{"*/15 * * * *", "*/20 * * * *"}, from, 24*time.Hour, 0, loc, 50)
	if err != nil {
		t.Fatalf("FindOverlaps exact: %v", err)
	}
	if rep.TotalCollisions != 24 {
		t.Fatalf("got %d collisions, want 24", rep.TotalCollisions)
	}

	// Staggered schedules: 0 * * * * vs 30 * * * * -> 0 exact collisions.
	repNone, err := FindOverlaps([]string{"0 * * * *", "30 * * * *"}, from, 24*time.Hour, 0, loc, 50)
	if err != nil {
		t.Fatalf("FindOverlaps none: %v", err)
	}
	if repNone.TotalCollisions != 0 {
		t.Fatalf("expected 0 collisions, got %d", repNone.TotalCollisions)
	}

	// Within 2 minutes: 0 * * * * (01:00..24:00) vs 1 * * * * (00:01..23:01) -> 23 collisions in 24h.
	repWithin, err := FindOverlaps([]string{"0 * * * *", "1 * * * *"}, from, 24*time.Hour, 2*time.Minute, loc, 10)
	if err != nil {
		t.Fatalf("FindOverlaps within: %v", err)
	}
	if repWithin.TotalCollisions != 23 || !repWithin.Truncated || len(repWithin.Collisions) != 10 {
		t.Fatalf("unexpected within report: total=%d truncated=%v len=%d", repWithin.TotalCollisions, repWithin.Truncated, len(repWithin.Collisions))
	}
}
