package doc

import (
	"path"
	"testing"
)

func TestGoLeanReviewAssumedPackageName(t *testing.T) {
	cleanFirstFailures := 0
	for _, test := range []struct {
		input string
		want  string
	}{
		{"pkg/go-name/v+2", "name"},
		{"./v-2", "v"},
		{"pkg/go-name/v9223372036854775808", "v9223372036854775808"},
		{"pkg/go-name/v2/", "v2"},
		{"pkg/go-go-name", "go"},
		{"pkg/go-名٢_𐐀!next", "名٢_𐐀"},
		{"pkg/go-name\xfftail", "name"},
	} {
		if got := assumedPackageName(test.input); got != test.want {
			t.Errorf("assumedPackageName(%q) = %q, want %q", test.input, got, test.want)
		}
		if assumedPackageName(path.Clean(test.input)) != test.want {
			cleanFirstFailures++
		}
	}
	if cleanFirstFailures != 1 {
		t.Fatalf("cleaning before finding the parent disagreed on %d fixtures, want 1", cleanFirstFailures)
	}
}
