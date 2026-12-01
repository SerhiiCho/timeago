package tests

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	ago "github.com/SerhiiCho/timeago/v4"
)

func TestParseWideTimestampRange(t *testing.T) {
	ago.Reconfigure(ago.Config{Language: ago.LangEn})

	const farFutureUnix = 4291747200

	var (
		now         = time.Now().UTC()
		futureYears = wholeYearsBetween(now, time.Unix(farFutureUnix, 0).UTC())
		wantFuture  = fmt.Sprintf("%d years", futureYears)
	)

	cases := []struct {
		name  string
		input any
		want  string
	}{
		{"time.Time 100 years ago", now.AddDate(-100, 0, 0), "100 years ago"},
		{"int64 far future", int64(farFutureUnix), wantFuture},
		{"uint32 far future", uint32(farFutureUnix), wantFuture},
		{"uint64 far future", uint64(farFutureUnix), wantFuture},
		{"string far future", strconv.FormatInt(farFutureUnix, 10), wantFuture},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ago.Parse(tc.input)
			if err != nil {
				t.Fatalf("Parse(%v): unexpected error: %v", tc.input, err)
			}

			if got != tc.want {
				t.Errorf("Parse(%v) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// wholeYearsBetween returns the number of fully elapsed years from `from` to `to`.
func wholeYearsBetween(from, to time.Time) int {
	years := to.Year() - from.Year()

	beforeAnniversary := to.Month() < from.Month() ||
		(to.Month() == from.Month() && to.Day() < from.Day())

	if beforeAnniversary {
		years--
	}

	return years
}
