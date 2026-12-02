package calendar

import (
	"testing"
	"time"
)

func TestLevelColorBuckets(t *testing.T) {
	cases := map[int]string{0: "#161b22", 1: "#0e4429", 2: "#0e4429", 3: "#006d32", 5: "#006d32", 6: "#26a641", 9: "#26a641", 10: "#39d353", 99: "#39d353"}
	for n, want := range cases {
		if got := LevelColor(n); got != want {
			t.Errorf("LevelColor(%d) = %s, want %s", n, got, want)
		}
	}
}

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
