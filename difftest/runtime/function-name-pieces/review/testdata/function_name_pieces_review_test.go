package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanNamePiecesReview(t *testing.T) {
	for _, c := range []struct {
		name string
		want [5]string
	}{
		{"", [5]string{}},
		{"runtime.gopanic", [5]string{"runtime.gopanic"}},
		{"名[]-fm", [5]string{"名", "[...]", "-fm", "", ""}},
		{"[[]]終", [5]string{"", "[...]", "終", "", ""}},
		{"[[]][]", [5]string{"", "[...]", "", "[...]", ""}},
		{"甲[map[string][]int] β [T[[]byte]]終", [5]string{"甲", "[...]", " β ", "[...]", "終"}},
	} {
		a, b, piece, d, e := runtime.FuncNamePiecesForPrint(c.name)
		if got := [5]string{a, b, piece, d, e}; got != c.want {
			t.Errorf("%q: got %q, want %q", c.name, got, c.want)
		}
	}
}
