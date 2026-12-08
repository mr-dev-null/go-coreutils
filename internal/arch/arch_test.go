package arch

import "testing"

func TestName(t *testing.T) {
	if got := Name(); got == "" {
		t.Fatal("Name() returned an empty string")
	}
}

func TestMachineNames(t *testing.T) {
	cases := map[string]string{
		"amd64":  "x86_64",
		"386":    "i686",
		"arm64":  "aarch64",
		"mipsle": "mipsel",
	}
	for goarch, want := range cases {
		if got := machine[goarch]; got != want {
			t.Errorf("machine[%q] = %q, want %q", goarch, got, want)
		}
	}
}
