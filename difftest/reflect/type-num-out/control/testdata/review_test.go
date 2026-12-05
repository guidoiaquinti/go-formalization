package reflect_test

import (
	"fmt"
	"reflect"
	"testing"
)

type resultProbe func(...string) (int, bool)
type countProbe int

type outResult struct {
	count int
	panic string
}

func readNumOut(t reflect.Type) (out outResult) {
	defer func() {
		if raised := recover(); raised != nil {
			if message, ok := raised.(string); ok {
				out.panic = message
			} else {
				out.panic = fmt.Sprintf("unexpected panic type %T", raised)
			}
		}
	}()
	return outResult{count: t.NumOut()}
}

func TestGoLeanNumOutReview(t *testing.T) {
	outputs := make([]reflect.Type, 128)
	for i := range outputs {
		outputs[i] = reflect.TypeFor[int]()
	}
	fixtures := []struct {
		typ  reflect.Type
		want outResult
	}{
		{reflect.TypeFor[func(...int)](), outResult{}},
		{reflect.TypeFor[resultProbe](), outResult{count: 2}},
		{reflect.TypeFor[func([]string) int](), outResult{count: 1}},
		{reflect.FuncOf(nil, outputs, false), outResult{count: 128}},
		{reflect.FuncOf([]reflect.Type{reflect.TypeFor[[]int]()}, outputs[:127], true), outResult{count: 127}},
		{reflect.TypeFor[countProbe](), outResult{panic: "reflect: NumOut of non-func type reflect_test.countProbe"}},
		{reflect.TypeFor[*resultProbe](), outResult{panic: "reflect: NumOut of non-func type *reflect_test.resultProbe"}},
	}
	for _, probe := range []struct {
		name string
		run  func(reflect.Type) outResult
		want int
	}{
		{"pinned method", readNumOut, 0},
		{"retain the variadic bit", func(t reflect.Type) outResult {
			if t.Kind() == reflect.Func {
				return outResult{count: int(reflect.GoLeanPackedNumOut(t))}
			}
			return readNumOut(t)
		}, 3},
		{"mask away the eighth result bit", func(t reflect.Type) outResult {
			if t.Kind() == reflect.Func {
				return outResult{count: int(reflect.GoLeanPackedNumOut(t) & 127)}
			}
			return readNumOut(t)
		}, 1},
		{"return the input count", func(t reflect.Type) outResult {
			if t.Kind() == reflect.Func {
				return outResult{count: t.NumIn()}
			}
			return readNumOut(t)
		}, 4},
		{"report kind instead of type name", func(t reflect.Type) outResult {
			if t.Kind() != reflect.Func {
				return outResult{panic: "reflect: NumOut of non-func type " + t.Kind().String()}
			}
			return readNumOut(t)
		}, 2},
	} {
		t.Run(probe.name, func(t *testing.T) {
			mismatches := 0
			for _, fixture := range fixtures {
				if probe.run(fixture.typ) != fixture.want {
					mismatches++
				}
			}
			if mismatches != probe.want {
				t.Fatalf("mismatches = %d, want %d", mismatches, probe.want)
			}
		})
	}
}
