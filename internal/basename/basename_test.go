package basename

import "testing"

func TestBase(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"", ""},
		{"/", "/"},
		{"///", "/"},
		{"/usr/bin/sort", "sort"},
		{"include/stdio.h", "stdio.h"},
		{"any/str1/", "str1"},
		{"plain", "plain"},
	}
	for _, tc := range cases {
		if got := Base(tc.name); got != tc.want {
			t.Errorf("Base(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestStripSuffix(t *testing.T) {
	cases := []struct {
		name, suffix, want string
	}{
		{"stdio.h", ".h", "stdio"},
		{"stdio.h", "", "stdio.h"},
		{"stdio.h", ".c", "stdio.h"},
		{".h", ".h", ".h"},
		{"archive.tar.gz", ".gz", "archive.tar"},
	}
	for _, tc := range cases {
		if got := StripSuffix(tc.name, tc.suffix); got != tc.want {
			t.Errorf("StripSuffix(%q, %q) = %q, want %q", tc.name, tc.suffix, got, tc.want)
		}
	}
}
