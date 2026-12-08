package id

import (
	"reflect"
	"testing"
)

func TestMergeGroupsPrependsPrimaryAndDeduplicates(t *testing.T) {
	got := mergeGroups("1000", []string{"24", "1000", "27", "24"})
	want := []string{"1000", "24", "27"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mergeGroups() = %v, want %v", got, want)
	}
}

func TestDefaultFormat(t *testing.T) {
	info := &Info{
		RealUID:          1000,
		EffectiveUID:     1000,
		RealGID:          1000,
		EffectiveGID:     1000,
		Username:         "user",
		PrimaryGroup:     "user",
		SupplementalGIDs: []string{"987654"},
	}
	if got, want := defaultFormat(info), "uid=1000(user) gid=1000(user) groups=987654(987654)"; got != want {
		t.Errorf("defaultFormat() = %q, want %q", got, want)
	}
}
