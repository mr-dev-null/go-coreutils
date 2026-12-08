package yes

import (
	"bytes"
	"testing"
)

func TestFillRepeatsLineToSize(t *testing.T) {
	buf := Fill("ab\n", 6)
	if !bytes.Equal(buf, []byte("ab\nab\n")) {
		t.Errorf("Fill() = %q, want %q", buf, "ab\nab\n")
	}
}

func TestFillAlwaysReturnsAtLeastOneCopy(t *testing.T) {
	buf := Fill("longer-than-size\n", 4)
	if !bytes.Equal(buf, []byte("longer-than-size\n")) {
		t.Errorf("Fill() = %q", buf)
	}
}
