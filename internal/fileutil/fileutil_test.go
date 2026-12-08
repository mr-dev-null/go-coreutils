package fileutil

import (
	"path/filepath"
	"testing"
)

func TestBufferSizeIsPositive(t *testing.T) {
	if got := BufferSize("-"); got <= 0 {
		t.Errorf("BufferSize(-) = %d, want > 0", got)
	}
}

func TestBufferSizeMissingFileUsesDefault(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if got := BufferSize(missing); got != 4*kb && got != 2*kb {
		t.Errorf("BufferSize(missing) = %d, want default", got)
	}
}
