package calendar

import "testing"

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
