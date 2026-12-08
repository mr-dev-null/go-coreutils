package rev

import (
	"strings"
	"testing"
)

func TestReverse(t *testing.T) {
	cases := map[string]string{
		"":            "",
		"abc":         "cba",
		"hello world": "dlrow olleh",
		"héllo":       "olléh",
	}
	for input, want := range cases {
		if got := Reverse(input); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestWriteReversesEachLine(t *testing.T) {
	var out strings.Builder
	input := "one\ntwo\n"
	if err := Write(&out, strings.NewReader(input)); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if want := "eno\nowt\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
