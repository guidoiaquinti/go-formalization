package runtime_test

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func reviewNestedName[T any](value T) T { return value }

func TestGoLeanRuntimeNameForPrintReview(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{"runtime.gopanic", "runtime.gopanic"},
		{"pkg.(*受[go.shape.map[string][]int]).呼[go.shape.[2][]byte]-fm", "pkg.(*受[...]).呼[...]-fm"},
		{"[[][x]][[y][]]", "[...][...]"},
		{"pkg.F[go.shape.[]int]-fm", "pkg.F[...]-fm"},
	} {
		if got := runtime.GoLeanFuncNameForPrint(c.raw); got != c.want {
			t.Errorf("%q: got %q, want %q", c.raw, got, c.want)
		}
	}
	raw := runtime.GoLeanProfileRawFunctionName(reflect.ValueOf(reviewNestedName[map[string][]int]).Pointer())
	if !strings.HasPrefix(raw, "runtime_test.reviewNestedName[") || strings.Count(raw, "[") < 3 {
		t.Fatalf("compiler did not emit nested brackets in the generic fixture: %q", raw)
	}
	const want = "runtime_test.reviewNestedName[...]"
	if got := runtime.GoLeanFuncNameForPrint(raw); got != want {
		t.Errorf("genuine raw name %q: got %q, want %q", raw, got, want)
	}
}
