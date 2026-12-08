package sleep

import (
	"testing"
	"time"
)

func TestParseInterval(t *testing.T) {
	cases := []struct {
		arg  string
		want time.Duration
	}{
		{"1", time.Second},
		{"1.5", 1500 * time.Millisecond},
		{"2s", 2 * time.Second},
		{"2m", 2 * time.Minute},
		{"3h", 3 * time.Hour},
		{"1d", 24 * time.Hour},
		{"0.5S", 500 * time.Millisecond},
	}
	for _, tc := range cases {
		got, err := ParseInterval(tc.arg)
		if err != nil {
			t.Errorf("ParseInterval(%q) returned error: %v", tc.arg, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseInterval(%q) = %v, want %v", tc.arg, got, tc.want)
		}
	}
}

func TestParseIntervalRejectsInvalidInput(t *testing.T) {
	for _, arg := range []string{"", "abc", "-1", "1x", "s"} {
		if _, err := ParseInterval(arg); err == nil {
			t.Errorf("ParseInterval(%q) did not return an error", arg)
		}
	}
}
