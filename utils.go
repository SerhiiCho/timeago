package timeago

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

func unixToTime(sec int64) (time.Time, error) {
	const (
		minUnixSec = math.MinInt64 / 1_000_000_000
		maxUnixSec = math.MaxInt64 / 1_000_000_000
	)

	if sec < minUnixSec || sec > maxUnixSec {
		return time.Time{}, errorf("timestamp %d is out of range", sec)
	}

	t := time.Unix(sec, 0)
	if t.Unix() != sec {
		return time.Time{}, errorf("timestamp %d is out of range", sec)
	}

	return t, nil
}

func uintToTime(userDate uint64) (time.Time, error) {
	if userDate > math.MaxInt64 {
		return time.Time{}, errorf("timestamp %d overflows int64", userDate)
	}

	return unixToTime(int64(userDate))
}

func parseLangSet(filePath string) (*LangSet, error) {
	content, err := langsFS.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not read language file: %w", err)
	}

	langSet := &LangSet{}

	if err := json.Unmarshal(content, &langSet); err != nil {
		return nil, fmt.Errorf("could not unmarshal language file: %w", err)
	}

	return langSet, nil
}

func isUnsignedInteger(date string) bool {
	if len(date) == 0 {
		return false
	}

	for i := 0; i < len(date); i++ {
		char := date[i]
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

func errorf(msg string, a ...any) error {
	return fmt.Errorf("[Timeago]: "+msg, a...)
}
