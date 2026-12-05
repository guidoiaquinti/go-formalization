package reflect_test

import (
	"iter"
	"reflect"
	"slices"
	"testing"
)

type independentMethodProbe struct{}

func (*independentMethodProbe) Zeta(string)    {}
func (*independentMethodProbe) Alpha() int     { return 1 }
func (*independentMethodProbe) Delta(int) bool { return true }
func (*independentMethodProbe) hidden()        {}

type independentMethodIface interface {
	hidden(int)
	Alpha(string) bool
}

type independentMethodMetadata struct {
	name, path string
	typ        reflect.Type
	index      int
	pc         uintptr
}

func independentMethodsMutant(sequence iter.Seq[reflect.Method], mutation int) iter.Seq[reflect.Method] {
	switch mutation {
	case 1:
		return func(yield func(reflect.Method) bool) {
			sequence(func(m reflect.Method) bool { yield(m); return true })
		}
	case 2:
		all := slices.Collect(sequence)
		index := 0
		return func(yield func(reflect.Method) bool) {
			for index < len(all) {
				method := all[index]
				index++
				if !yield(method) {
					return
				}
			}
		}
	case 3:
		all := slices.Collect(sequence)
		slices.Reverse(all)
		return slices.Values(all)
	default:
		return sequence
	}
}

func TestGoLeanRtypeMethodsControl(t *testing.T) {
	meta := func(name string, index int, method any) independentMethodMetadata {
		function := reflect.ValueOf(method)
		return independentMethodMetadata{name, "", function.Type(), index, function.Pointer()}
	}
	fixtures := []struct {
		descriptor reflect.Type
		methods    []independentMethodMetadata
	}{
		{reflect.TypeFor[*independentMethodProbe](), []independentMethodMetadata{
			meta("Alpha", 0, (*independentMethodProbe).Alpha),
			meta("Delta", 1, (*independentMethodProbe).Delta),
			meta("Zeta", 2, (*independentMethodProbe).Zeta),
		}},
		{reflect.TypeFor[independentMethodIface](), []independentMethodMetadata{
			{"Alpha", "", reflect.TypeFor[func(string) bool](), 0, 0},
			{"hidden", reflect.TypeFor[independentMethodProbe]().PkgPath(), reflect.TypeFor[func(int)](), 1, 0},
		}},
		{reflect.TypeFor[int](), nil},
	}
	for mutation, wantFailures := range []int{0, 3, 6, 8} {
		failures := 0
		for _, c := range fixtures {
			sequence := independentMethodsMutant(reflect.GoLeanRtypeMethods(c.descriptor), mutation)
			for _, limit := range []int{1, 0, 2, 0} {
				var got []independentMethodMetadata
				sequence(func(method reflect.Method) bool {
					var pc uintptr
					if method.Func.IsValid() {
						pc = method.Func.Pointer()
					}
					got = append(got, independentMethodMetadata{method.Name, method.PkgPath, method.Type, method.Index, pc})
					return limit == 0 || len(got) < limit
				})
				expected := c.methods
				if limit > 0 {
					expected = expected[:min(limit, len(expected))]
				}
				if !slices.Equal(got, expected) {
					failures++
					if mutation == 0 {
						t.Logf("%v limit %d: got %+v, want %+v", c.descriptor, limit, got, expected)
					}
				}
			}
		}
		if failures != wantFailures {
			t.Errorf("mutation %d: got %d failures, want %d", mutation, failures, wantFailures)
		}
	}
}
