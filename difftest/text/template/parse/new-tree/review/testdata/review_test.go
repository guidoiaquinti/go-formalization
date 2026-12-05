package parse

import (
	"slices"
	"testing"
)

func TestGoLeanNewTreeReview(t *testing.T) {
	const name = " \xff\x00"
	check := func(call func(string, ...map[string]any) *Tree) bool {
		funcs := make([]map[string]any, 0, 3)
		first, second := call(name, funcs...), call(name, funcs...)
		if first == nil || second == nil || first == second || first.Name != name ||
			first.ParseName != "" || first.Root != nil || len(first.funcs) != 0 || cap(first.funcs) != 3 {
			return false
		}
		return &first.funcs[:1][0] == &funcs[:1][0] && call(name).funcs == nil
	}
	if !check(New) {
		t.Error("New did not preserve the variadic backing array or expected initial state")
	}
	if check(func(name string, funcs ...map[string]any) *Tree {
		return &Tree{Name: name, funcs: slices.Clone(funcs[:cap(funcs)])[:len(funcs)]}
	}) {
		t.Error("control accepted copying the variadic backing array")
	}
}
