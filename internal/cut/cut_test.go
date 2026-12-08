package cut

import (
	"strings"
	"testing"
)

func TestWriteSelectsField(t *testing.T) {
	var out strings.Builder
	input := "a:b:c\nd:e:f\n"
	if err := Write(&out, strings.NewReader(input), ":", 2); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if want := "b\ne\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestWritePassesThroughLinesWithoutDelimiter(t *testing.T) {
	var out strings.Builder
	input := "a:b:c\nonly-one-field\n"
	if err := Write(&out, strings.NewReader(input), ":", 3); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if want := "c\nonly-one-field\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestWriteDefaultTabDelimiter(t *testing.T) {
	var out strings.Builder
	input := "a\tb\tc\n"
	if err := Write(&out, strings.NewReader(input), "\t", 3); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if want := "c\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestWriteEmptyDelimiterPassesThrough(t *testing.T) {
	var out strings.Builder
	input := "a:b\n"
	if err := Write(&out, strings.NewReader(input), "", 1); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if want := "a:b\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
