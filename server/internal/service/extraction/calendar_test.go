package extraction

import (
	"strings"
	"testing"
	"time"
)

func TestCalendar(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{
			name: "mid October, a Wednesday",
			now:  time.Date(2026, 10, 14, 9, 30, 0, 0, time.UTC),
			want: "- today: 2026-10-14\n" +
				"- yesterday: 2026-10-13\n" +
				"- this week (Monday to Sunday): 2026-10-12 to 2026-10-18\n" +
				"- last week: 2026-10-05 to 2026-10-11\n" +
				"- this month: 2026-10-01 to 2026-10-31\n" +
				"- last month: 2026-09-01 to 2026-09-30\n" +
				"- this quarter: 2026-10-01 to 2026-12-31\n" +
				"- last quarter: 2026-07-01 to 2026-09-30\n" +
				"- this year: 2026-01-01 to 2026-12-31\n" +
				"- last year: 2025-01-01 to 2025-12-31",
		},
		{
			name: "a Sunday in early January looks back across the year boundary",
			now:  time.Date(2027, 1, 3, 23, 59, 0, 0, time.UTC),
			want: "- today: 2027-01-03\n" +
				"- yesterday: 2027-01-02\n" +
				"- this week (Monday to Sunday): 2026-12-28 to 2027-01-03\n" +
				"- last week: 2026-12-21 to 2026-12-27\n" +
				"- this month: 2027-01-01 to 2027-01-31\n" +
				"- last month: 2026-12-01 to 2026-12-31\n" +
				"- this quarter: 2027-01-01 to 2027-03-31\n" +
				"- last quarter: 2026-10-01 to 2026-12-31\n" +
				"- this year: 2027-01-01 to 2027-12-31\n" +
				"- last year: 2026-01-01 to 2026-12-31",
		},
		{
			name: "leap year February and a non-UTC clock",
			now:  time.Date(2028, 3, 1, 1, 0, 0, 0, time.FixedZone("IST", 5*3600+1800)),
			want: "- today: 2028-02-29\n" +
				"- yesterday: 2028-02-28\n" +
				"- this week (Monday to Sunday): 2028-02-28 to 2028-03-05\n" +
				"- last week: 2028-02-21 to 2028-02-27\n" +
				"- this month: 2028-02-01 to 2028-02-29\n" +
				"- last month: 2028-01-01 to 2028-01-31\n" +
				"- this quarter: 2028-01-01 to 2028-03-31\n" +
				"- last quarter: 2027-10-01 to 2027-12-31\n" +
				"- this year: 2028-01-01 to 2028-12-31\n" +
				"- last year: 2027-01-01 to 2027-12-31",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := calendar(tc.now); got != tc.want {
				t.Errorf("calendar() =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestMonths(t *testing.T) {
	got := months(2028)

	for _, want := range []string{
		"- January: 2028-01-01 to 2028-01-31\n",
		"- February: 2028-02-01 to 2028-02-29\n",
		"- December: 2028-12-01 to 2028-12-31",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("months(2028) is missing %q:\n%s", want, got)
		}
	}
	if lines := strings.Count(got, "\n") + 1; lines != 12 {
		t.Errorf("months(2028) has %d lines, want 12", lines)
	}
}
