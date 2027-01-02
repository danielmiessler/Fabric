package template

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDateTimePlugin(t *testing.T) {
	plugin := &DateTimePlugin{}
	now := time.Now()

	tests := []struct {
		name      string
		operation string
		value     string
		validate  func(string) error
		wantErr   bool
	}{
		{
			name:      "now returns RFC3339",
			operation: "now",
			validate: func(got string) error {
				if _, err := time.Parse(time.RFC3339, got); err != nil {
					return err
				}
				return nil
			},
		},
		{
			name:      "time returns HH:MM:SS",
			operation: "time",
			validate: func(got string) error {
				if _, err := time.Parse("15:04:05", got); err != nil {
					return err
				}
				return nil
			},
		},
		{
			name:      "unix returns timestamp",
			operation: "unix",
			validate: func(got string) error {
				if _, err := strconv.ParseInt(got, 10, 64); err != nil {
					return err
				}
				return nil
			},
		},
		{
			name:      "today returns YYYY-MM-DD",
			operation: "today",
			validate: func(got string) error {
				if _, err := time.Parse("2006-01-02", got); err != nil {
					return err
				}
				return nil
			},
		},
		{
			name:      "full returns long date",
			operation: "full",
			validate: func(got string) error {
				if !strings.Contains(got, now.Month().String()) {
					return fmt.Errorf("full date missing month name")
				}
				return nil
			},
		},
		{
			name:      "endofweek returns the Saturday of the current week",
			operation: "endofweek",
			validate: func(got string) error {
				end, err := time.Parse("2006-01-02", got)
				if err != nil {
					return err
				}
				start, err := time.Parse("2006-01-02", now.AddDate(0, 0, -int(now.Weekday())).Format("2006-01-02"))
				if err != nil {
					return err
				}
				if end.Weekday() != time.Saturday || end.Sub(start) != 6*24*time.Hour {
					return fmt.Errorf("expected Saturday 6 days after %s, got %s", start.Format("2006-01-02"), got)
				}
				return nil
			},
		},
		{
			name:      "relative positive hours",
			operation: "rel",
			value:     "2h",
			validate: func(got string) error {
				t, err := time.Parse(time.RFC3339, got)
				if err != nil {
					return err
				}
				expected := now.Add(2 * time.Hour)
				if t.Hour() != expected.Hour() {
					return fmt.Errorf("expected hour %d, got %d", expected.Hour(), t.Hour())
				}
				return nil
			},
		},
		{
			name:      "relative negative days",
			operation: "rel",
			value:     "-2d",
			validate: func(got string) error {
				t, err := time.Parse("2006-01-02", got)
				if err != nil {
					return err
				}
				expected := now.AddDate(0, 0, -2)
				if t.Day() != expected.Day() {
					return fmt.Errorf("expected day %d, got %d", expected.Day(), t.Day())
				}
				return nil
			},
		},
		{
			name:      "invalid operation",
			operation: "invalid",
			wantErr:   true,
		},
		{
			name:      "empty relative value",
			operation: "rel",
			value:     "",
			wantErr:   true,
		},
		{
			name:      "invalid relative format",
			operation: "rel",
			value:     "2x",
			wantErr:   true,
		},
		{
			name:      "relative weeks overflow",
			operation: "rel",
			value:     "9223372036854775807w",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := plugin.Apply(tt.operation, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("DateTimePlugin.Apply() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && tt.validate != nil {
				if err := tt.validate(got); err != nil {
					t.Errorf("DateTimePlugin.Apply() validation failed: %v", err)
				}
			}
		})
	}
}

func TestDateTimePluginPeriodBoundaries(t *testing.T) {
	plugin := &DateTimePlugin{}
	kolkata := time.FixedZone("IST", 5*3600+30*60)
	// Minute 45 is not on a half-hour mark. Truncate(time.Hour) gives 10:30 here, not 10:00.
	wednesday := time.Date(2026, time.December, 2, 10, 45, 0, 0, kolkata)
	sunday := time.Date(2026, time.November, 29, 10, 45, 0, 0, kolkata)
	saturday := time.Date(2026, time.December, 5, 10, 45, 0, 0, kolkata)
	leapFebruary := time.Date(2028, time.February, 10, 10, 45, 0, 0, kolkata)

	tests := []struct {
		operation string
		now       time.Time
		want      string
	}{
		{"startofweek", wednesday, "2026-11-29"},
		{"endofweek", wednesday, "2026-12-05"},
		{"endofweek", sunday, "2026-12-05"},
		{"endofweek", saturday, "2026-12-05"},
		{"startofhour", wednesday, "2026-12-02T10:00:00+05:30"},
		{"endofhour", wednesday, "2026-12-02T10:59:59+05:30"},
		{"startofmonth", wednesday, "2026-12-01"},
		{"endofmonth", wednesday, "2026-12-31"},
		{"startofmonth", leapFebruary, "2028-02-01"},
		{"endofmonth", leapFebruary, "2028-02-29"},
	}

	for _, tt := range tests {
		t.Run(tt.operation+"/"+tt.now.Weekday().String(), func(t *testing.T) {
			got, err := plugin.applyAt(tt.now, tt.operation, "")
			if err != nil {
				t.Fatalf("%s at %v: unexpected error: %v", tt.operation, tt.now, err)
			}
			if got != tt.want {
				t.Errorf("%s at %v = %q, want %q", tt.operation, tt.now, got, tt.want)
			}
		})
	}
}

func TestDateTimePluginHourAtDSTFallBack(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skipf("time zone data not available: %v", err)
	}
	plugin := &DateTimePlugin{}
	// The second 01:45 on the fall-back day. The offset is -08:00.
	now := time.Date(2026, time.November, 1, 9, 45, 0, 0, time.UTC).In(la)

	for operation, want := range map[string]string{
		"startofhour": "2026-11-01T01:00:00-08:00",
		"endofhour":   "2026-11-01T01:59:59-08:00",
	} {
		got, err := plugin.applyAt(now, operation, "")
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", operation, err)
		}
		if got != want {
			t.Errorf("%s at %v = %q, want %q", operation, now, got, want)
		}
	}
}
