package cronx

import (
	"fmt"
	"slices"
	"time"
)

// Collision records a point in time (or tight window) where two or more cron
// schedules fire together.
type Collision struct {
	Time        time.Time     `json:"time"`
	Spread      time.Duration `json:"spread"`
	Expressions []string      `json:"expressions"`
}

// OverlapReport summarizes colliding trigger times across multiple schedules.
type OverlapReport struct {
	From            time.Time   `json:"from"`
	Until           time.Time   `json:"until"`
	Within          string      `json:"within"`
	TotalCollisions int         `json:"total_collisions"`
	Truncated       bool        `json:"truncated"`
	Collisions      []Collision `json:"collisions"`
}

const maxRunsPerSchedule = 100000

// FindOverlaps parses all expressions and detects timestamps within
// (from, from+window] where at least two distinct expressions fire at the same
// time (or within `within` of each other).
func FindOverlaps(exprs []string, from time.Time, window, within time.Duration, loc *time.Location, limit int) (*OverlapReport, error) {
	if len(exprs) < 2 {
		return nil, fmt.Errorf("overlap check requires at least 2 cron expressions")
	}
	if window <= 0 {
		return nil, fmt.Errorf("window must be positive")
	}
	if within < 0 {
		return nil, fmt.Errorf("within duration cannot be negative")
	}
	if limit <= 0 {
		limit = 50
	}
	if loc == nil {
		loc = time.Local
	}

	schedules := make([]*Schedule, len(exprs))
	for i, e := range exprs {
		s, err := Parse(e, loc)
		if err != nil {
			return nil, fmt.Errorf("expression %d (%q): %w", i+1, e, err)
		}
		schedules[i] = s
	}

	start := from.In(loc)
	until := start.Add(window)

	type event struct {
		at   time.Time
		idx  int
		expr string
	}
	var events []event
	for i, s := range schedules {
		cur := start
		for count := 0; count < maxRunsPerSchedule; count++ {
			runs, err := s.Next(cur, 1)
			if err != nil || len(runs) == 0 {
				break
			}
			at := runs[0]
			if at.After(until) {
				break
			}
			events = append(events, event{at: at, idx: i, expr: exprs[i]})
			cur = at
		}
	}

	slices.SortStableFunc(events, func(a, b event) int {
		if a.at.Before(b.at) {
			return -1
		}
		if a.at.After(b.at) {
			return 1
		}
		return a.idx - b.idx
	})

	var collisions []Collision
	total := 0
	for i := 0; i < len(events); {
		j := i + 1
		seen := map[int]bool{events[i].idx: true}
		groupExprs := []string{events[i].expr}
		maxAt := events[i].at

		for j < len(events) && events[j].at.Sub(events[i].at) <= within {
			if !seen[events[j].idx] {
				seen[events[j].idx] = true
				groupExprs = append(groupExprs, events[j].expr)
				if events[j].at.After(maxAt) {
					maxAt = events[j].at
				}
			}
			j++
		}
		if len(seen) >= 2 {
			total++
			if len(collisions) < limit {
				collisions = append(collisions, Collision{
					Time:        events[i].at,
					Spread:      maxAt.Sub(events[i].at),
					Expressions: groupExprs,
				})
			}
			i = j
		} else {
			i++
		}
	}

	return &OverlapReport{
		From:            start,
		Until:           until,
		Within:          within.String(),
		TotalCollisions: total,
		Truncated:       total > len(collisions),
		Collisions:      collisions,
	}, nil
}
