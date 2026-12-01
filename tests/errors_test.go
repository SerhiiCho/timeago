package tests

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	ago "github.com/SerhiiCho/timeago/v4"
)

func TestParseUintOverflow(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	cases := []struct {
		name    string
		date    any
		bitness []int
	}{
		{
			name:    "max int64 + 1",
			date:    uint64(math.MaxInt64) + 1,
			bitness: []int{32, 64},
		},
		{
			name:    "max uint + 1",
			date:    uint(math.MaxInt) + 1,
			bitness: []int{64},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !slices.Contains(tc.bitness, strconv.IntSize) {
				t.Skipf("requires an architecture with bitness %v", tc.bitness)
			}

			res, err := ago.Parse(tc.date)
			if err == nil {
				t.Fatalf("want an error for Parse(%T), got %q instead", tc.date, res)
			}

			if res != "" {
				t.Errorf("want empty result, got %q instead", res)
			}
		})
	}
}

func TestParseInvalidDateString(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	cases := []struct {
		name string
		date string
	}{
		{
			name: "empty string",
			date: "",
		},
		{
			name: "random text",
			date: "not a date",
		},
		{
			name: "month out of range",
			date: "2026-13-01 00:00:00",
		},
		{
			name: "day out of range",
			date: "2026-02-30 00:00:00",
		},
		{
			name: "wrong format",
			date: "25.11.2026",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ago.Parse(tc.date)
			if err == nil {
				t.Fatalf("want an error for Parse(%q), got %q instead", tc.date, res)
			}

			if res != "" {
				t.Errorf("want empty result, got %q instead", res)
			}
		})
	}
}

func TestParseInvalidDateType(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	cases := []any{nil, 1.5, true, []int{1}}

	for _, date := range cases {
		t.Run(strconv.Quote(fmt.Sprintf("%v", date)), func(t *testing.T) {
			res, err := ago.Parse(date)
			if err == nil {
				t.Fatalf("want an error for Parse(%T), got %q instead", date, res)
			}

			if res != "" {
				t.Errorf("want empty result, got %q instead", res)
			}
		})
	}
}

func TestParseInvalidLocation(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	ago.Reconfigure(ago.Config{Language: ago.LangEn, Location: "Mars/Olympus"})

	cases := []struct {
		name string
		date any
	}{
		{name: "datetime string", date: "2026-11-25 10:00:00"},
		{name: "time.Time value", date: time.Now().Add(-time.Minute)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ago.Parse(tc.date)
			if err == nil {
				t.Fatalf("want an error, got %q instead", res)
			}

			if res != "" {
				t.Errorf("want empty result, got %q instead", res)
			}
		})
	}
}

func TestParseInvalidLanguage(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	ago.Reconfigure(ago.Config{Language: "xx"})

	res, err := ago.Parse(time.Now().Add(-time.Minute))
	if err == nil {
		t.Fatalf("want an error, got %q instead", res)
	}

	if res != "" {
		t.Errorf("want empty result, got %q instead", res)
	}

	want := `[Timeago]: language "xx" is not supported`
	if err.Error() != want {
		t.Errorf("want error %q, got %q instead", want, err.Error())
	}
}

func TestParseTimestampStringOverflow(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	res, err := ago.Parse("9223372036854775808")
	if err == nil {
		t.Fatalf("want an error, got %q instead", res)
	}

	if res != "" {
		t.Errorf("want empty result, got %q instead", res)
	}

	if !strings.HasPrefix(err.Error(), "[Timeago]: ") {
		t.Errorf("want %q prefix, got %q instead", "[Timeago]: ", err.Error())
	}
}

func TestParseErrorsHavePrefix(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	cases := []struct {
		name string
		conf ago.Config
		date any
	}{
		{
			name: "unsupported language",
			conf: ago.Config{Language: "pt"},
			date: time.Now(),
		},
		{
			name: "numeric string out of int64 range",
			conf: ago.Config{Language: ago.LangEn},
			date: "99999999999999999999",
		},
		{
			name: "invalid datetime string",
			conf: ago.Config{Language: ago.LangEn},
			date: "not a date",
		},
		{
			name: "unsupported type",
			conf: ago.Config{Language: ago.LangEn},
			date: 1.5,
		},
		{
			name: "invalid location",
			conf: ago.Config{Language: ago.LangEn, Location: "Mars/Olympus"},
			date: time.Now(),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ago.Reconfigure(tc.conf)

			_, err := ago.Parse(tc.date)
			if err == nil {
				t.Fatal("want an error, got nil")
			}

			if !strings.HasPrefix(err.Error(), "[Timeago]: ") {
				t.Errorf("want %q prefix, got %q instead", "[Timeago]: ", err.Error())
			}
		})
	}
}

func TestParseTimestampOutOfRange(t *testing.T) {
	t.Cleanup(func() {
		ago.Reconfigure(ago.Config{Language: ago.LangEn})
	})

	cases := []struct {
		name string
		date any
	}{
		{name: "max int64", date: int64(math.MaxInt64)},
		{name: "min int64", date: int64(math.MinInt64)},
		{name: "max int64 string", date: strconv.FormatInt(math.MaxInt64, 10)},
		{name: "min int64 string", date: strconv.FormatInt(math.MinInt64, 10)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ago.Parse(tc.date)
			if err == nil {
				t.Fatalf("want an error for Parse(%v), got %q instead", tc.date, res)
			}

			if res != "" {
				t.Errorf("want empty result, got %q instead", res)
			}
		})
	}
}
