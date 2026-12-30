package sandbox

import "testing"

func TestNormalizeName(t *testing.T) {
	for in, want := range map[string]string{"": "", "  Ada ": "ada", "BOB": "bob", "a B": "a b"} {
		if got := NormalizeName(in); got != want {
			t.Errorf("NormalizeName(%q) = %q, want %q", in, got, want)
		}
	}
}
