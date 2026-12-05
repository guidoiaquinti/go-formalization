package constraint

import (
	"strings"
	"testing"
)

func TestGoLeanReviewBuildDirectives(t *testing.T) {
	type fixture struct {
		line, expr string
		ok         bool
	}
	goCases := []fixture{
		{"//go:build", "", true},
		{"//go:build\r\n", "", true},
		{"//go:build\u00a0\u202f", "", true},
		{"//go:build\u00a0linux &&\tarm64\u202f\r\n", "linux &&\tarm64", true},
		{"//go:build \xff!\x00", "\xff!\x00", true},
		{"//go:build (", "(", true},
		{"//go:build \talpha\u2028beta ", "alpha\u2028beta", true},
		{" //go:build x", "", false},
		{"//go:builder x", "", false},
		{"//go:buildx\u00a0", "", false},
		{"//go:build\u200bx", "", false},
		{"//go:build\xff", "", false},
		{"//go:build\n x", "", false},
		{"//go:build\n\n", "", false},
		{"// go:build x", "", false},
	}
	plusCases := []fixture{
		{"//+build x", "x", true},
		{"// +build\r\n", "", true},
		{"//\u00a0+build\u202f", "", true},
		{"//\u00a0+build\u202flinux,arm64\t darwin\u3000\r\n", "linux,arm64\t darwin", true},
		{"//+build \xff!\x00\u200b", "\xff!\x00\u200b", true},
		{"//+build (", "(", true},
		{"//+build a\t b\r\n", "a\t b", true},
		{"// +build alpha\u2028beta ", "alpha\u2028beta", true},
		{" // +build x", "", false},
		{"// +builder x", "", false},
		{"// +buildx\u00a0", "", false},
		{"//\u200b+build x", "", false},
		{"// +build\xff", "", false},
		{"//\n+build x", "", false},
		{"// +build\n\n", "", false},
		{"//go:build x", "", false},
	}
	for _, spec := range []struct {
		cases []fixture
		is    func(string) bool
		split func(string) (string, bool)
	}{
		{goCases, IsGoBuild, splitGoBuild},
		{plusCases, IsPlusBuild, splitPlusBuild},
	} {
		for _, test := range spec.cases {
			if actual := spec.is(test.line); actual != test.ok {
				t.Errorf("recognition for %q = %t, want %t", test.line, actual, test.ok)
			}
			if expr, ok := spec.split(test.line); expr != test.expr || ok != test.ok {
				t.Errorf("split for %q = (%q, %t), want (%q, %t)", test.line, expr, ok, test.expr, test.ok)
			}
		}
	}

	trimBeforeGoBuild := func(line string) bool { return IsGoBuild(strings.TrimLeft(line, " \t")) }
	requirePlusSpace := func(line string) bool {
		return strings.HasPrefix(line, "// ") && IsPlusBuild(line)
	}
	replaceInvalidGoBuild := func(line string) (string, bool) {
		expr, ok := splitGoBuild(line)
		return strings.ToValidUTF8(expr, "\ufffd"), ok
	}
	splitPlusFields := func(line string) (string, bool) {
		expr, ok := splitPlusBuild(line)
		return strings.Join(strings.Fields(expr), " "), ok
	}

	var failures [4]int
	for _, test := range goCases {
		if trimBeforeGoBuild(test.line) != test.ok {
			failures[0]++
		}
		if expr, ok := replaceInvalidGoBuild(test.line); expr != test.expr || ok != test.ok {
			failures[2]++
		}
	}
	for _, test := range plusCases {
		if requirePlusSpace(test.line) != test.ok {
			failures[1]++
		}
		if expr, ok := splitPlusFields(test.line); expr != test.expr || ok != test.ok {
			failures[3]++
		}
	}
	if failures != [4]int{1, 6, 1, 3} {
		t.Errorf("candidate mismatch counts = %v, want [1 6 1 3]", failures)
	}
	t.Logf("%d build directive profiles matched public recognition and private splitting", len(goCases)+len(plusCases))
}
