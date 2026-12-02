package calendar

import (
	"testing"
	"time"
)

func TestStats(t *testing.T) {
	c := Calendar{
		{Missing, Missing, 0, 2, 3, 0, 1},
		{4, 5, 6, 0, 0, 1, 1},
		{2, Missing, Missing, Missing, Missing, Missing, Missing},
	}
	s := c.Stats()
	want := Stats{Total: 25, ActiveDays: 9, Days: 13, LongestStreak: 4, CurrentStreak: 3, BestDay: 6, Max: 6}
	if s != want {
		t.Fatalf("Stats() = %+v, want %+v", s, want)
	}
}

func TestWeeklyTotals(t *testing.T) {
	c := Calendar{{Missing, 1, 2, 0, 0, 0, 0}, {3, 0, 0, 0, 0, 0, 4}}
	got := c.WeeklyTotals()
	if len(got) != 2 || got[0] != 3 || got[1] != 7 {
		t.Fatalf("WeeklyTotals() = %v", got)
	}
}

func TestBestMonth(t *testing.T) {
	// Sunday 2026-01-25: week 0 is Jan 25-31, week 1 is Feb 1-7.
	start := time.Date(2026, 1, 25, 0, 0, 0, 0, time.UTC)
	c := Calendar{{5, 0, 0, 0, 0, 0, 1}, {2, 2, 1, 0, 0, 0, 0}}
	got := c.BestMonth(start)
	if got.Month != time.January || got.Year != 2026 || got.Total != 6 {
		t.Fatalf("BestMonth() = %+v, want January 2026 with 6", got)
	}
	c[1][3] = 2 // February now has 7
	if got := c.BestMonth(start); got.Month != time.February || got.Total != 7 {
		t.Fatalf("BestMonth() = %+v, want February with 7", got)
	}
}
