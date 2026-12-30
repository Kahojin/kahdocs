package config

import (
	"fmt"
	"time"
)

// Timestamp layouts. A stamp (history entries, markers) is minute precision in the project zone;
// an instant (decision headers) also carries its UTC offset.
const (
	StampLayout   = "2006-01-02T15:04"
	InstantLayout = "2006-01-02T15:04-07:00"
)

// NowMinute is the current time in the project zone, truncated to the minute.
func (c *Config) NowMinute() time.Time {
	return c.Now().In(c.Loc).Truncate(time.Minute)
}

// FormatStamp renders a time as a project-zone stamp.
func (c *Config) FormatStamp(t time.Time) string { return t.In(c.Loc).Format(StampLayout) }

// FormatInstant renders a time with its offset, in the project zone.
func (c *Config) FormatInstant(t time.Time) string { return t.In(c.Loc).Format(InstantLayout) }

// ParseStamp reads a project-zone stamp.
func (c *Config) ParseStamp(s string) (time.Time, error) {
	t, err := time.ParseInLocation(StampLayout, s, c.Loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp %q (expected YYYY-MM-DDTHH:MM)", s)
	}
	return t, nil
}

// ParseInstant reads an instant with offset ("Z" accepted).
func (c *Config) ParseInstant(s string) (time.Time, error) {
	if t, err := time.Parse(InstantLayout, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02T15:04Z", s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp %q (expected YYYY-MM-DDTHH:MM+hh:mm)", s)
}
