package head

import (
	"strings"
	"testing"
)

func TestWriteLines(t *testing.T) {
	var out strings.Builder
	writeLines(&out, strings.NewReader("one\ntwo\nthree\n"), 2, false)
	if want := "one\ntwo\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestWriteLinesZeroTerminated(t *testing.T) {
	var out strings.Builder
	writeLines(&out, strings.NewReader("one\x00two\x00three\x00"), 1, true)
	if want := "one\x00"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestPipeBytes(t *testing.T) {
	var out strings.Builder
	pipe(&out, strings.NewReader("abcdef"), "input", false, options{bytes: 3})
	if want := "abc"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestPipeHeaderForMultipleFiles(t *testing.T) {
	var out strings.Builder
	pipe(&out, strings.NewReader("a\n"), "file", true, options{lines: 1})
	if want := "==> file <==\na\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestPipeQuietSuppressesHeader(t *testing.T) {
	var out strings.Builder
	pipe(&out, strings.NewReader("a\n"), "file", true, options{lines: 1, quiet: true})
	if want := "a\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
