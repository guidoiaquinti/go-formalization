package doc

import "testing"

func TestGoLeanFirstSentenceReview(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"", ""},
		{"A. Next word. End.", "A. Next word."},
		{"AA.\tNext.", "AA."},
		{"Ω. One.\rTwo.", "Ω. One."},
		{"Word。Other", "Word。"},
		{"Word．Other", "Word．"},
		{"one.\u00a0two.", "one.\u00a0two."},
		{"one.\nTwo", "one."},
		{"\xff. Next", "\xff."},
	} {
		if got := firstSentence(test.input); got != test.want {
			t.Errorf("firstSentence(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
