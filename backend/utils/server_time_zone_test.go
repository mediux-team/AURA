package utils

import (
	"testing"
	"time"
)

func TestServerTimeZone(t *testing.T) {
	// TZ is the time zone when it's set
	t.Setenv("TZ", "America/Chicago")
	if got := ServerTimeZone(); got != "America/Chicago" {
		t.Errorf("time zone = %q, want America/Chicago", got)
	}
	// A TZ that isn't a time zone isn't used
	t.Setenv("TZ", "Not/A_Zone")
	if got := ServerTimeZone(); got == "Not/A_Zone" {
		t.Errorf("time zone = %q, want it not used", got)
	}
}

func TestFormatDisplayDate(t *testing.T) {
	oldLocal := time.Local
	t.Cleanup(func() { time.Local = oldLocal })
	time.Local = time.FixedZone("EST", -5*60*60)

	if got := FormatDisplayDate(time.Date(2026, 11, 11, 18, 0, 7, 0, time.UTC)); got != "11/11/2026 at 1:00:07 PM" {
		t.Errorf("date = %q, want 11/11/2026 at 1:00:07 PM", got)
	}
}
