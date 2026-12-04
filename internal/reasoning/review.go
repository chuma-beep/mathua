package reasoning

import "time"

// ReviewDue says whether an exercise that has been attempted should come back
// into the queue now. It is a plain spacing rule computed from the attempt
// history: a miss stays due until it is solved, and a solved exercise returns
// after three days, then ten, then thirty.
func ReviewDue(solvedCount, attempts, lastScore int, last time.Time, now time.Time) bool {
	if attempts == 0 {
		return false
	}
	if lastScore < 100 {
		return true
	}
	days := 30
	switch {
	case solvedCount <= 1:
		days = 3
	case solvedCount == 2:
		days = 10
	}
	return !last.IsZero() && now.Sub(last) >= time.Duration(days)*24*time.Hour
}
