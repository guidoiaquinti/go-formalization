package runtime_test

import (
	"runtime"
	"strings"
	"testing"
)

func balancedGroupLength(group string) int {
	depth := 0
	for i, r := range group {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	panic("review fixture has unbalanced brackets")
}

func redact(name string, groupLength func(string) int, maxGroups int) string {
	var result strings.Builder
	for range maxGroups {
		i := strings.IndexByte(name, '[')
		if i < 0 {
			break
		}
		result.WriteString(name[:i])
		result.WriteString("[...]")
		group := name[i:]
		name = group[groupLength(group):]
	}
	result.WriteString(name)
	return result.String()
}

func exactAlias(name string, other func(string) string) string {
	if name == "runtime.gopanic" {
		return "panic"
	}
	return other(name)
}

func TestGoLeanPrintFunctionNameControl(t *testing.T) {
	fixtures := []struct{ name, want string }{
		{"runtime.gopanic", "panic"},
		{"prefix.runtime.gopanic", "prefix.runtime.gopanic"},
		{"runtime.gopanicx", "runtime.gopanicx"},
		{"runtime.gopanic-fm", "runtime.gopanic-fm"},
		{"runtime.gopanic[A]", "runtime.gopanic[...]"},
		{"process.日本", "process.日本"},
		{"pkg.F[A]", "pkg.F[...]"},
		{"pkg.F[T[A]]-fm", "pkg.F[...]-fm"},
		{"pkg.(*T[A]).Méthode[B]-fm", "pkg.(*T[...]).Méthode[...]-fm"},
		{"pkg.(*T[[]A]).日本[Map[string][]int]-fm", "pkg.(*T[...]).日本[...]-fm"},
		{"[A][B]", "[...][...]"},
		{"[]", "[...]"},
	}
	for _, impl := range []struct {
		name       string
		mismatches int
		observe    func(string) string
	}{
		{"Go", 0, runtime.CaptureGoLeanPrintedFunctionName},
		{"skip-panic-alias", 1, func(name string) string { return redact(name, balancedGroupLength, 2) }},
		{"broad-panic-alias", 4, func(name string) string {
			return redact(strings.Replace(name, "runtime.gopanic", "panic", 1), balancedGroupLength, 2)
		}},
		{"greedy-group", 3, func(name string) string {
			return exactAlias(name, func(name string) string {
				return redact(name, func(s string) int { return strings.LastIndexByte(s, ']') + 1 }, 1)
			})
		}},
		{"first-closing-bracket", 2, func(name string) string {
			return exactAlias(name, func(name string) string {
				return redact(name, func(s string) int { return strings.IndexByte(s, ']') + 1 }, 2)
			})
		}},
		{"first-group-only", 3, func(name string) string {
			return exactAlias(name, func(name string) string { return redact(name, balancedGroupLength, 1) })
		}},
	} {
		var bad []string
		for _, fixture := range fixtures {
			if got := impl.observe(fixture.name); got != fixture.want {
				bad = append(bad, fixture.name)
			}
		}
		if len(bad) != impl.mismatches {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.mismatches, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
