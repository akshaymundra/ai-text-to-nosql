package extraction

import (
	"fmt"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

type period struct {
	label string
	from  time.Time
	to    time.Time
}

// calendar lists the relative periods with their dates for the day of now. Small models get calendar arithmetic
// wrong ("this year" as today until December), so the prompt hands them the dates to copy.
func calendar(now time.Time) string {
	now = now.UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	quarterStart := time.Date(day.Year(), time.Month((int(day.Month())-1)/3*3+1), 1, 0, 0, 0, 0, time.UTC)
	yearStart := time.Date(day.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)

	periods := []period{
		{"today", day, day},
		{"yesterday", day.AddDate(0, 0, -1), day.AddDate(0, 0, -1)},
		{"this week (Monday to Sunday)", weekStart, weekStart.AddDate(0, 0, 6)},
		{"last week", weekStart.AddDate(0, 0, -7), weekStart.AddDate(0, 0, -1)},
		{"this month", monthStart, monthStart.AddDate(0, 1, -1)},
		{"last month", monthStart.AddDate(0, -1, 0), monthStart.AddDate(0, 0, -1)},
		{"this quarter", quarterStart, quarterStart.AddDate(0, 3, -1)},
		{"last quarter", quarterStart.AddDate(0, -3, 0), quarterStart.AddDate(0, 0, -1)},
		{"this year", yearStart, yearStart.AddDate(1, 0, -1)},
		{"last year", yearStart.AddDate(-1, 0, 0), yearStart.AddDate(0, 0, -1)},
	}

	lines := make([]string, len(periods))
	for i, p := range periods {
		if p.from.Equal(p.to) {
			lines[i] = fmt.Sprintf("- %s: %s", p.label, p.from.Format(dateLayout))
			continue
		}
		lines[i] = fmt.Sprintf("- %s: %s to %s", p.label, p.from.Format(dateLayout), p.to.Format(dateLayout))
	}
	return strings.Join(lines, "\n")
}

// months lists every month of year with its first and last day, so a month named in a request is a lookup too.
func months(year int) string {
	lines := make([]string, 12)
	for i := range lines {
		first := time.Date(year, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		last := first.AddDate(0, 1, -1)
		lines[i] = fmt.Sprintf("- %s: %s to %s", first.Month(), first.Format(dateLayout), last.Format(dateLayout))
	}
	return strings.Join(lines, "\n")
}
