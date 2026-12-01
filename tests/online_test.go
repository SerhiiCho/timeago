package tests

import (
	"fmt"
	"testing"
	"time"

	ago "github.com/SerhiiCho/timeago/v4"
)

func TestParseWithOnlineFlag(t *testing.T) {
	cases := []struct {
		date time.Time
		res  string
	}{
		{subMins(1), "1 minute ago"},
		{subMins(2), "2 minutes ago"},
		{subMins(9), "9 minutes ago"},
		{subMins(10), "10 minutes ago"},
		{subMins(11), "11 minutes ago"},
		{subMins(20), "20 minutes ago"},
		{subMins(21), "21 minutes ago"},
		{subMins(22), "22 minutes ago"},
		{subMins(30), "30 minutes ago"},
		{subMins(31), "31 minutes ago"},
		{subHours(1), "1 hour ago"},
		{subHours(2), "2 hours ago"},
		{subHours(9), "9 hours ago"},
		{subHours(10), "10 hours ago"},
		{subHours(11), "11 hours ago"},
		{subHours(20), "20 hours ago"},
		{subHours(21), "21 hours ago"},
		{subHours(23), "23 hours ago"},
		{subDays(1), "1 day ago"},
		{subDays(2), "2 days ago"},
		{subDays(6), "6 days ago"},
		{subWeeks(1), "1 week ago"},
		{subWeeks(2), "2 weeks ago"},
		{subWeeks(3), "3 weeks ago"},
		{subMonths(1), "1 month ago"},
		{subMonths(2), "2 months ago"},
		{subMonths(3), "3 months ago"},
		{subMonths(4), "4 months ago"},
		{subMonths(5), "5 months ago"},
		{subMonths(6), "6 months ago"},
		{subMonths(7), "7 months ago"},
		{subMonths(8), "8 months ago"},
		{subMonths(9), "9 months ago"},
		{subMonths(10), "10 months ago"},
		{subMonths(11), "11 months ago"},
		{subMonths(12), "1 year ago"},
		{subYears(1), "1 year ago"},
		{subYears(2), "2 years ago"},
		{subYears(21), "21 years ago"},
		{subYears(31), "31 years ago"},
		{subYears(100), "100 years ago"},
	}

	ago.Reconfigure(ago.Config{Language: ago.LangEn})

	for _, tc := range cases {
		t.Run("result for "+tc.date.String(), func(test *testing.T) {
			res, err := ago.Parse(tc.date, ago.OptOnline)
			assertResult(test, tc.res, res, err)
		})
	}

	for secs := 0; secs < 60; secs++ {
		t.Run(fmt.Sprintf("%d seconds ago is Online", secs), func(test *testing.T) {
			res, err := ago.Parse(secsAgo(secs), ago.OptOnline)
			assertResult(test, "Online", res, err)
		})
	}
}

func TestOnlineThresholdConfiguration(t *testing.T) {
	cases := []struct {
		secs      int
		res       string
		threshold int
	}{
		{10, "Online", 12},
		{10, "10 seconds ago", 8},
		{20, "Online", 22},
		{20, "20 seconds ago", 18},
		{30, "Online", 32},
		{30, "30 seconds ago", 28},
		{40, "Online", 42},
		{40, "40 seconds ago", 38},
		{50, "Online", 52},
		{50, "50 seconds ago", 48},
		{53, "53 seconds ago", 5},
		{57, "Online", 60},
		{57, "57 seconds ago", 55},
	}

	for _, tc := range cases {
		t.Run(
			fmt.Sprintf("%d seconds ago with threshold %d", tc.secs, tc.threshold),
			func(test *testing.T) {
				ago.Reconfigure(ago.Config{
					Language:        ago.LangEn,
					OnlineThreshold: tc.threshold,
				})

				out, err := ago.Parse(secsAgo(tc.secs), ago.OptOnline)
				assertResult(test, tc.res, out, err)
			},
		)
	}
}

func TestJustNowThresholdConfiguration(t *testing.T) {
	cases := []struct {
		secs      int
		res       string
		threshold int
	}{
		{10, "Только что", 12},
		{10, "10 секунд назад", 8},
		{20, "Только что", 22},
		{20, "20 секунд назад", 18},
		{30, "Только что", 32},
		{30, "30 секунд назад", 28},
		{40, "Только что", 42},
		{40, "40 секунд назад", 38},
		{50, "Только что", 52},
		{50, "50 секунд назад", 48},
		{53, "53 секунды назад", 5},
		{57, "Только что", 60},
		{57, "57 секунд назад", 55},
	}

	for _, tc := range cases {
		t.Run(
			fmt.Sprintf("%d seconds ago with threshold %d", tc.secs, tc.threshold),
			func(test *testing.T) {
				ago.Reconfigure(ago.Config{
					Language:         ago.LangRu,
					JustNowThreshold: tc.threshold,
				})

				out, err := ago.Parse(secsAgo(tc.secs), ago.OptJustNow)
				assertResult(test, tc.res, out, err)
			},
		)
	}
}
