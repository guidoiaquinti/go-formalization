package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type numMethodPrivate interface{ hidden() }
type numMethodPublic interface{ Exported() }
type numMethodMixed interface {
	numMethodPrivate
	numMethodPublic
}
type numMethodRepeated interface {
	numMethodMixed
	numMethodPrivate
	Exported()
}
type numMethodGeneric[T any] interface {
	Consume(T)
	consume(T)
}

func TestGoLeanInterfaceNumMethod(t *testing.T) {
	var rows strings.Builder
	fixtures := []struct {
		descriptor       reflect.Type
		exported, hidden int
	}{
		{reflect.TypeFor[any](), 0, 0},
		{reflect.TypeFor[numMethodPrivate](), 0, 1},
		{reflect.TypeFor[numMethodPublic](), 1, 0},
		{reflect.TypeFor[numMethodMixed](), 1, 1},
		{reflect.TypeFor[numMethodRepeated](), 1, 1},
		{reflect.TypeFor[numMethodGeneric[int]](), 1, 1},
		{reflect.TypeFor[numMethodGeneric[string]](), 1, 1},
		{reflect.TypeFor[interface {
			first()
			second()
			third()
		}](), 0, 3},
		{reflect.TypeFor[interface {
			Alpha()
			Beta()
			last()
		}](), 2, 1},
		{reflect.TypeFor[interface {
			numMethodRepeated
			Extra()
			extra()
		}](), 2, 2},
	}
	for _, c := range fixtures {
		want := c.exported + c.hidden
		got := reflect.GoLeanInterfaceNumMethod(c.descriptor)
		if got != want {
			t.Fatalf("%v: NumMethod = %d, want %d", c.descriptor, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d|%d\n", c.exported, c.hidden, got)
	}
	func() {
		defer func() {
			raised := recover()
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("nil receiver panic = %T %v, want runtime.Error", raised, raised)
			}
		}()
		reflect.GoLeanInterfaceNumMethod(nil)
	}()
	fmt.Fprintln(&rows, "0 0 0|nil receiver panic")
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_INTERFACE_NUM_METHOD"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
