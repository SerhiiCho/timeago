package timeago

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	secondsPerMinute = 60
	secondsPerHour   = 60 * secondsPerMinute
	secondsPerDay    = 24 * secondsPerHour
	secondsPerWeek   = 7 * secondsPerDay
)

// parser holds the state of a single Parse call. Keeping it local
// makes Parse safe to call from multiple goroutines.
type parser struct {
	conf     Config
	langSet  *LangSet
	options  []opt
	isFuture bool

	// cacheVersion is the cache version observed before conf was read.
	cacheVersion uint64
}

func newParser(opts []opt) *parser {
	// The version must be read before the config. If a reconfiguration
	// lands in between, the version is already outdated and the language
	// set is not cached.
	version := currentCacheVersion()

	return &parser{
		conf:         getConfig(),
		options:      append([]opt{}, opts...),
		cacheVersion: version,
	}
}

type timeNumbers struct {
	Seconds int64
	Minutes int64
	Hours   int64
	Days    int64
	Weeks   int64
	Months  int64
	Years   int64
}

func (p *parser) dateToTime(date any) (time.Time, error) {
	switch userDate := date.(type) {
	case int:
		return unixToTime(int64(userDate))
	case int32:
		return unixToTime(int64(userDate))
	case int64:
		return unixToTime(userDate)
	case uint:
		return uintToTime(uint64(userDate))
	case uint32:
		return unixToTime(int64(userDate))
	case uint64:
		return uintToTime(userDate)
	case string:
		if isUnsignedInteger(userDate) {
			return strTimestampToTime(userDate)
		}
		return p.strToTime(userDate)
	default:
		parsed, ok := date.(time.Time)
		if !ok {
			return time.Time{}, errorf("unsupported date type %T", date)
		}
		return parsed, nil
	}
}

func strTimestampToTime(userDate string) (time.Time, error) {
	sec, err := strconv.ParseInt(userDate, 10, 64)
	if err != nil {
		return time.Time{}, errorf("%v", err)
	}

	return unixToTime(sec)
}

func (p *parser) strToTime(userDate string) (time.Time, error) {
	if !p.conf.isLocationProvided() {
		parsedTime, err := time.Parse(time.DateTime, userDate)
		if err != nil {
			return time.Time{}, errorf("%v", err)
		}

		return parsedTime, nil
	}

	loc, err := p.conf.location()
	if err != nil {
		return time.Time{}, err
	}

	parsedTime, err := time.ParseInLocation(time.DateTime, userDate, loc)
	if err != nil {
		return time.Time{}, errorf("%v", err)
	}

	return parsedTime, nil
}

func (p *parser) computeTimeSince(t, now time.Time) (string, error) {
	// Adjust times based on location if provided
	var err error
	if t, now, err = p.adjustTimesForLocation(t, now); err != nil {
		return "", err
	}

	timeInSec := p.computeTimeDiff(t, now)

	langSet, err := p.newLangSet()
	if err != nil {
		return "", err
	}

	p.langSet = langSet

	if p.optionIsEnabled(OptOnline) && timeInSec < int64(p.conf.OnlineThreshold) {
		return langSet.Online, nil
	}

	if p.optionIsEnabled(OptJustNow) && timeInSec < int64(p.conf.JustNowThreshold) {
		return langSet.JustNow, nil
	}

	langForms, timeNum := p.findLangForms(timeInSec, t, now)

	timeUnit, err := p.computeTimeUnit(langForms, timeNum)
	if err != nil {
		return "", err
	}

	return p.mergeFinalOutput(timeNum, timeUnit, p.computeSuffix()), nil
}

// adjustTimesForLocation adjusts the given times based on the provided location.
func (p *parser) adjustTimesForLocation(t, now time.Time) (time.Time, time.Time, error) {
	if !p.conf.isLocationProvided() {
		return t, now, nil
	}

	loc, err := p.conf.location()
	if err != nil {
		return t, now, err
	}

	return t.In(loc), now.In(loc), nil
}

// computeTimeDiff returns the absolute time difference in seconds.
func (p *parser) computeTimeDiff(t, now time.Time) int64 {
	diff := now.Sub(t)
	if diff < 0 {
		p.isFuture = true
		p.enableOption(OptUpcoming)
		diff = -diff
	}

	// round to the nearest second. 1.2 -> 1 sec, 1.6 -> 2 sec
	return int64(diff.Round(time.Second) / time.Second)
}

func (p *parser) mergeFinalOutput(timeNum int64, timeUnit, suffix string) string {
	replacer := strings.NewReplacer(
		"{timeUnit}", timeUnit,
		"{num}", strconv.FormatInt(timeNum, 10),
		"{ago}", suffix,
	)

	return strings.TrimSpace(replacer.Replace(p.langSet.Format))
}

func (p *parser) findLangForms(timeInSec int64, t, now time.Time) (LangForms, int64) {
	nums := calculateTimeNumbers(timeInSec)
	nums.Months = int64(calendarMonthsBetween(t, now))
	nums.Years = nums.Months / 12

	switch {
	case timeInSec < 60:
		return p.langSet.Second, nums.Seconds
	case nums.Minutes < 60:
		return p.langSet.Minute, nums.Minutes
	case nums.Hours < 24:
		return p.langSet.Hour, nums.Hours
	case nums.Days < 7:
		return p.langSet.Day, nums.Days
	case nums.Weeks < 4:
		return p.langSet.Week, nums.Weeks
	case nums.Months < 12:
		if nums.Months == 0 {
			nums.Months = 1
		}
		return p.langSet.Month, nums.Months
	}

	if nums.Years == 0 {
		nums.Years = 1
	}

	return p.langSet.Year, nums.Years
}

func (p *parser) computeSuffix() string {
	if p.optionIsEnabled(OptNoSuffix) || p.isFuture {
		return ""
	}

	return p.langSet.Ago
}

func calculateTimeNumbers(secs int64) timeNumbers {
	return timeNumbers{
		Seconds: secs,
		Minutes: secs / secondsPerMinute,
		Hours:   secs / secondsPerHour,
		Days:    secs / secondsPerDay,
		Weeks:   secs / secondsPerWeek,
	}
}

func calendarMonthsBetween(t, now time.Time) int {
	if t.After(now) {
		t, now = now, t
	}

	t = t.In(now.Location())

	// Round to the second so microsecond drift between the caller's clock and
	// ours can't make an exact N-month difference count as N-1.
	t = t.Round(time.Second)
	now = now.Round(time.Second)

	months := (now.Year()-t.Year())*12 + int(now.Month()-t.Month())
	if addMonthsClamped(t, months).After(now) {
		months--
	}

	return months
}

func addMonthsClamped(t time.Time, months int) time.Time {
	// Anchor on the 1st so time.Date normalizes month/year overflow
	// in both directions without spilling into the next month.
	first := time.Date(t.Year(), t.Month()+time.Month(months), 1, 0, 0, 0, 0, t.Location())
	lastDay := first.AddDate(0, 1, -1).Day()

	return time.Date(
		first.Year(), first.Month(), min(t.Day(), lastDay),
		t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location(),
	)
}

func (p *parser) computeTimeUnit(langForm LangForms, num int64) (string, error) {
	form, err := p.timeUnitForm(num)
	if err != nil {
		return "", err
	}

	if unit, ok := langForm[form]; ok {
		return unit, nil
	}

	return langForm["other"], nil
}

func (p *parser) timeUnitForm(num int64) (string, error) {
	rule, err := identifyGrammarRules(num, p.conf.Language)
	if err != nil {
		return "", err
	}

	switch {
	case rule.Zero:
		return "zero", nil
	case rule.One:
		return "one", nil
	case rule.Few:
		return "few", nil
	case rule.Two:
		return "two", nil
	case rule.Many:
		return "many", nil
	}

	return "other", nil
}

func (p *parser) newLangSet() (*LangSet, error) {
	filePath := fmt.Sprintf("langs/%s.json", p.conf.Language)

	cacheMu.RLock()
	cached, ok := cachedJsonRes[filePath]
	cacheMu.RUnlock()

	if ok {
		return cached, nil
	}

	langSet, err := parseLangSet(filePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errorf("language %q is not supported", p.conf.Language)
		}

		return nil, err
	}

	langSet = applyCustomTranslations(langSet, p.conf.Translations)

	cacheMu.Lock()
	if cacheVersion == p.cacheVersion {
		cachedJsonRes[filePath] = langSet
	}
	cacheMu.Unlock()

	return langSet, nil
}

func (p *parser) enableOption(opt opt) {
	p.options = append(p.options, opt)
}

func (p *parser) optionIsEnabled(opt opt) bool {
	return slices.Contains(p.options, opt)
}
