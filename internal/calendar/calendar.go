// Package calendar holds the contribution calendar and the numbers derived
// from it.
package calendar

import "time"

// Calendar is indexed [week][weekday] (0 = Sunday). Days that GitHub does not
// report (before the first day / after today) hold Missing.
type Calendar [][]int

const Missing = -1

// Stats are the figures shown on the LED scoreboard.
type Stats struct {
	Total         int
	ActiveDays    int
	Days          int
	LongestStreak int
	CurrentStreak int
	BestDay       int
	Max           int
}

// Stats walks the calendar in chronological order.
func (c Calendar) Stats() Stats {
	var s Stats
	run := 0
	for _, week := range c {
		for _, n := range week {
			if n == Missing {
				continue
			}
			s.Days++
			s.Total += n
			if n > 0 {
				s.ActiveDays++
				run++
				s.LongestStreak = max(s.LongestStreak, run)
			} else {
				run = 0
			}
			s.BestDay = max(s.BestDay, n)
		}
	}
	s.CurrentStreak = run
	s.Max = s.BestDay
	return s
}

// WeeklyTotals sums each week's contributions.
func (c Calendar) WeeklyTotals() []int {
	out := make([]int, len(c))
	for w, week := range c {
		for _, n := range week {
			if n > 0 {
				out[w] += n
			}
		}
	}
	return out
}

// Month is one calendar month's total.
type Month struct {
	Year  int
	Month time.Month
	Total int
}

// BestMonth returns the month with the most contributions. start is the date
// of calendar[0][0] (always a Sunday: GitHub weeks start on Sunday, and days
// before the first reported one are Missing). Ties go to the most recent month.
func (c Calendar) BestMonth(start time.Time) Month {
	var best, cur Month
	for w, week := range c {
		for d, n := range week {
			if n == Missing {
				continue
			}
			day := start.AddDate(0, 0, w*7+d)
			if day.Year() != cur.Year || day.Month() != cur.Month {
				cur = Month{Year: day.Year(), Month: day.Month()}
			}
			cur.Total += n
			if cur.Total >= best.Total {
				best = cur
			}
		}
	}
	return best
}
