package cat

import (
	"strings"
	"testing"
)

func run(t *testing.T, input string, opt options) string {
	t.Helper()
	var out strings.Builder
	if err := Write(&out, strings.NewReader(input), opt); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	return out.String()
}

func TestWriteCopiesInput(t *testing.T) {
	if got, want := run(t, "one\ntwo\n", options{}), "one\ntwo\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteKeepsMissingTrailingNewline(t *testing.T) {
	if got, want := run(t, "one\ntwo", options{}), "one\ntwo"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteNumbersLines(t *testing.T) {
	got := run(t, "one\ntwo\n", options{numberLines: true})
	want := "     1\tone\n     2\ttwo\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteNumbersOnlyNonBlankLines(t *testing.T) {
	got := run(t, "one\n\n   \n", options{numberNonBlank: true})
	want := "     1\tone\n\n     2\t   \n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteSqueezesBlankLines(t *testing.T) {
	got := run(t, "one\n\n\n\ntwo\n", options{squeezeBlank: true})
	want := "one\n\ntwo\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteShowsEndsAndTabs(t *testing.T) {
	got := run(t, "a\tb\n", options{showEnds: true, showTabs: true})
	want := "a^Ib$\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteDoesNotMarkUnterminatedLine(t *testing.T) {
	if got, want := run(t, "abc", options{showEnds: true}), "abc"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrinterContinuesNumberingAcrossFiles(t *testing.T) {
	var out strings.Builder
	p := &printer{opt: options{numberLines: true}}
	if err := p.write(&out, strings.NewReader("one\n")); err != nil {
		t.Fatal(err)
	}
	if err := p.write(&out, strings.NewReader("two\n")); err != nil {
		t.Fatal(err)
	}
	if want := "     1\tone\n     2\ttwo\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestVisible(t *testing.T) {
	cases := map[string]string{
		"ok":      "ok",
		"\x01":    "^A",
		"\x7f":    "^?",
		"\x80":    "M-^@",
		"\xa0":    "M- ",
		"\xff":    "M-^?",
		"a\tb\nc": "a\tb\nc", // TAB and LFD are left to -T
	}
	for input, want := range cases {
		if got := visible(input); got != want {
			t.Errorf("visible(%q) = %q, want %q", input, got, want)
		}
	}
}
