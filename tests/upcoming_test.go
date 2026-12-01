package tests

import (
	"testing"
	"time"

	ago "github.com/SerhiiCho/timeago/v4"
)

func TestParseWithUpcomingFlag(t *testing.T) {
	cases := []struct {
		date time.Time
		res  string
		lang string
	}{
		{subMins(1), "1 minute ago", "en"},
		{subMins(2), "2 minutes ago", "en"},
		{subMins(3), "3 minutes ago", "en"},
		{subMins(4), "4 minutes ago", "en"},
		{subMins(5), "5 minutes ago", "en"},
		{subMins(10), "10 minutes ago", "en"},
		{subMins(11), "11 minutes ago", "en"},
		{subMins(20), "20 minutes ago", "en"},
		{subMins(21), "21 minutes ago", "en"},
		{subMins(22), "22 minutes ago", "en"},
		{subMins(30), "30 minutes ago", "en"},
		{subMins(31), "31 minutes ago", "en"},
		{subHours(1), "1 hour ago", "en"},
		{subHours(2), "2 hours ago", "en"},
		{subHours(9), "9 hours ago", "en"},
		{subHours(10), "10 hours ago", "en"},
		{subHours(11), "11 hours ago", "en"},
		{subHours(20), "20 hours ago", "en"},
		{subHours(21), "21 hours ago", "en"},
		{subHours(23), "23 hours ago", "en"},
		{subDays(1), "1 day ago", "en"},
		{subDays(2), "2 days ago", "en"},
		{subDays(6), "6 days ago", "en"},
		{subWeeks(1), "1 week ago", "en"},
		{subWeeks(2), "2 weeks ago", "en"},
		{subWeeks(3), "3 weeks ago", "en"},
		{subMonths(1), "1 month ago", "en"},
		{subMonths(2), "2 months ago", "en"},
		{subMonths(3), "3 months ago", "en"},
		{subMonths(4), "4 months ago", "en"},
		{subMonths(5), "5 months ago", "en"},
		{subMonths(6), "6 months ago", "en"},
		{subMonths(7), "7 months ago", "en"},
		{subMonths(8), "8 months ago", "en"},
		{subMonths(9), "9 months ago", "en"},
		{subMonths(10), "10 months ago", "en"},
		{subMonths(11), "11 months ago", "en"},
		{subMonths(12), "1 year ago", "en"},
		{subYears(4), "4 years ago", "en"},
		{subYears(5), "5 years ago", "en"},
		{subYears(11), "11 years ago", "en"},
		{subYears(29), "29 years ago", "en"},
		{subYears(92), "92 years ago", "en"},
		{subMins(1), "1 минута назад", "ru"},
		{subMins(2), "2 минуты назад", "ru"},
		{subMonths(3), "3 месяца назад", "ru"},
		{subWeeks(2), "2 недели назад", "ru"},
		{subYears(77), "77 лет назад", "ru"},
		{addMins(1), "1 minute", "en"},
		{addHours(2), "2 hours", "en"},
		{addTime(day + time.Second), "1 day", "en"},
		{addTime(week + time.Second), "1 week", "en"},
		{addHours(1), "1 час", "ru"},
	}

	for _, tc := range cases {
		t.Run(tc.date.String(), func(test *testing.T) {
			ago.Reconfigure(ago.Config{Language: tc.lang})

			res, err := ago.Parse(tc.date, ago.OptUpcoming)

			if err != nil {
				test.Errorf("want nil error, got %v instead", err)
			}

			if res != tc.res {
				test.Errorf("want %q, got %q instead", tc.res, res)
			}
		})
	}
}
