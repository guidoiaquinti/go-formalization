package types

import "testing"

func TestGoLeanAsGoVersionReview(t *testing.T) {
	for _, witness := range []struct{ input, want string }{
		{"go1", "go1"},
		{"go2", "go2.0"},
		{"go1.0rc0", "go1"},
		{"go1.27rc2-\xff", "go1.27"},
		{"go1.27.1-custom", "go1.27"},
		{"go1.27.1rc2", ""},
		{"go01.27", ""},
		{"go1.27rc01", ""},
		{"go1.27{", ""},
		{"go1:", ""},
		{"go1.27rc:", ""},
		{"go1.27preview", "go1.27"},
		{"go999999999999999999999.0", "go999999999999999999999.0"},
	} {
		if got := string(asGoVersion(witness.input)); got != witness.want {
			t.Errorf("asGoVersion(%q) = %q, want %q", witness.input, got, witness.want)
		}
	}
}
