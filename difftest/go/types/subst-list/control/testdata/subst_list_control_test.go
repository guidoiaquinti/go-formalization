package types

import (
	"slices"
	"testing"
)

func TestGoLeanSubstListControl(t *testing.T) {
	type runner func([]*Var, func(*Var) *Var) []*Var
	type sentinel struct{ message string }
	fault := &sentinel{"stop after first change"}
	original := NewVar(1, nil, "same", Typ[Int])
	distinct := NewVar(1, nil, "same", Typ[Int])
	alternative := NewVar(2, nil, "other", Typ[String])
	fixtures := []struct {
		name                                  string
		input, callbackResults, output, trace []*Var
		panicAt                               int
	}{
		{"all unchanged", []*Var{original, distinct, nil}, []*Var{original, distinct, nil}, nil, []*Var{original, distinct, nil}, -1},
		{"last change to nil", []*Var{original, distinct, alternative}, []*Var{original, distinct, nil}, []*Var{original, distinct, nil}, []*Var{original, distinct, alternative}, -1},
		{"same metadata, unequal pointer and repeated value", []*Var{original, nil, original}, []*Var{distinct, nil, alternative}, []*Var{distinct, nil, alternative}, []*Var{original, nil, original}, -1},
		{"panic after first change", []*Var{original, distinct, alternative}, []*Var{distinct}, nil, []*Var{original, distinct}, 1},
	}
	check := func(run runner) []bool {
		failed := make([]bool, len(fixtures))
		for i, f := range fixtures {
			in := slices.Clone(f.input)
			var got, visited []*Var
			var raised any
			func() {
				defer func() { raised = recover() }()
				got = run(in, func(v *Var) *Var {
					step := len(visited)
					visited = append(visited, v)
					if step == f.panicAt {
						panic(fault)
					}
					if step >= len(f.callbackResults) {
						return v
					}
					return f.callbackResults[step]
				})
			}()
			if f.panicAt >= 0 {
				failed[i] = raised != fault || got != nil || !slices.Equal(visited, f.trace) || !slices.Equal(in, f.input)
			} else {
				failed[i] = raised != nil || (got == nil) != (f.output == nil) || !slices.Equal(got, f.output) ||
					!slices.Equal(visited, f.trace) || !slices.Equal(in, f.input)
				if len(got) > 0 {
					got[0] = alternative
					failed[i] = failed[i] || !slices.Equal(in, f.input)
				}
			}
		}
		return failed
	}
	controls := []struct {
		name string
		run  runner
		want []bool
	}{
		{"pinned", substList[*Var], []bool{false, false, false, false}},
		{"always returns a slice", func(in []*Var, f func(*Var) *Var) []*Var {
			if result := substList(in, f); result != nil {
				return result
			}
			return slices.Clone(in)
		}, []bool{true, false, false, false}},
		{"drops all changes after the first", func(in []*Var, f func(*Var) *Var) []*Var {
			changed := false
			return substList(in, func(v *Var) *Var {
				u := f(v)
				if changed {
					return v
				}
				changed = u != v
				return u
			})
		}, []bool{false, false, true, false}},
		{"writes to source storage", func(in []*Var, f func(*Var) *Var) []*Var {
			if result := substList(in, f); result != nil {
				copy(in, result)
				return in
			}
			return nil
		}, []bool{false, true, true, false}},
		{"replaces panic", func(in []*Var, f func(*Var) *Var) (out []*Var) {
			defer func() {
				if recover() != nil {
					out = nil
				}
			}()
			return substList(in, f)
		}, []bool{false, false, false, true}},
	}
	for _, ctrl := range controls {
		if got := check(ctrl.run); !slices.Equal(got, ctrl.want) {
			t.Errorf("%s: failed cases %v, want %v", ctrl.name, got, ctrl.want)
		}
	}
}
