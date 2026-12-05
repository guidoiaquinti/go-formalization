package gob

import "testing"

func TestGoLeanOverflowReview(t *testing.T) {
	cases := []struct{ name, want string }{
		{"", "value for \"\" out of range"},
		{" A ", "value for \" A \" out of range"},
		{"\" out of range", "value for \"\" out of range\" out of range"},
		{"a\\b\"c", "value for \"a\\b\"c\" out of range"},
		{"\xff\x00é\n", "value for \"\xff\x00é\n\" out of range"},
	}
	for _, c := range cases {
		got := overflow(c.name)
		if got == nil || got.Error() != c.want {
			t.Fatalf("overflow(%q) = %q, want %q", c.name, got, c.want)
		}
	}
	t.Logf("%d independent literal overflow error messages passed", len(cases))
}
