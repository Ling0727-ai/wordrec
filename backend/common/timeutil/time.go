package timeutil

import "time"

const Format = time.RFC3339

func NowUTC() string {
	return time.Now().UTC().Format(Format)
}

func AfterHoursUTC(hours int) string {
	return time.Now().UTC().Add(time.Duration(hours) * time.Hour).Format(Format)
}

func ParseUTC(s string) (time.Time, error) {
	return time.Parse(Format, s)
}
