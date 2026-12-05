package reflect_test

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

const pointerError = "reflect: call of reflect.Value.Cap on ptr to non-array Value"

func capResult(capacity func(reflect.Value) int, value reflect.Value) (result string) {
	defer func() {
		if p := recover(); p != nil {
			switch p := p.(type) {
			case *reflect.ValueError:
				result = fmt.Sprintf("ValueError:%s:%s", p.Method, p.Kind)
			case string:
				result = "string:" + p
			default:
				panic(p)
			}
		}
	}()
	return strconv.Itoa(capacity(value))
}

func TestGoLeanCapNonSliceControl(t *testing.T) {
	type array [6]int
	var items array
	var empty [0]int
	open := make(chan int, 5)
	open <- 1
	open <- 2
	closed := make(chan int, 5)
	closed <- 1
	closed <- 2
	close(closed)
	full := make(chan int, 1)
	full <- 1
	private := struct{ c chan int }{make(chan int, 4)}
	directCap := reflect.GoLeanCapNonSlice
	fixtures := []struct {
		name  string
		value reflect.Value
		want  string
	}{
		{"named array", reflect.ValueOf(items), strconv.Itoa(len(items))},
		{"empty array", reflect.ValueOf(empty), strconv.Itoa(len(empty))},
		{"live array pointer", reflect.ValueOf(&items), strconv.Itoa(len(items))},
		{"nil array pointer", reflect.ValueOf((*array)(nil)), strconv.Itoa(len(items))},
		{"nil empty array pointer", reflect.ValueOf((*[0]int)(nil)), strconv.Itoa(len(empty))},
		{"partially filled channel", reflect.ValueOf(open), strconv.Itoa(cap(open))},
		{"closed receive-only channel", reflect.ValueOf((<-chan int)(closed)), strconv.Itoa(cap(closed))},
		{"full channel", reflect.ValueOf(full), strconv.Itoa(cap(full))},
		{"nil channel", reflect.ValueOf((chan int)(nil)), "0"},
		{"unbuffered channel", reflect.ValueOf(make(chan int)), "0"},
		{"unexported channel field", reflect.ValueOf(private).Field(0), strconv.Itoa(cap(private.c))},
		{"nil nonarray pointer", reflect.ValueOf((*int)(nil)), "string:" + pointerError},
		{"live nonarray pointer", reflect.ValueOf(new([]int)), "string:" + pointerError},
		{"slice with spare capacity", reflect.ValueOf(make([]int, 2, 7)), "ValueError:reflect.Value.Cap:slice"},
		{"invalid value", reflect.Value{}, "ValueError:reflect.Value.Cap:invalid"},
		{"boolean", reflect.ValueOf(true), "ValueError:reflect.Value.Cap:bool"},
		{"map", reflect.ValueOf(map[int]int{1: 2}), "ValueError:reflect.Value.Cap:map"},
	}
	for _, impl := range []struct {
		name     string
		capacity func(reflect.Value) int
		failures int
	}{
		{"Go", directCap, 0},
		{"channel occupancy", func(v reflect.Value) int {
			if v.Kind() == reflect.Chan {
				return v.Len()
			}
			return directCap(v)
		}, 3},
		{"zero nil array pointer", func(v reflect.Value) int {
			if v.Kind() == reflect.Pointer && v.IsNil() && v.Type().Elem().Kind() == reflect.Array {
				return 0
			}
			return directCap(v)
		}, 1},
		{"public slice fast path", reflect.Value.Cap, 1},
		{"generic pointer error", func(v reflect.Value) int {
			if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() != reflect.Array {
				panic(&reflect.ValueError{Method: "reflect.Value.Cap", Kind: reflect.Pointer})
			}
			return directCap(v)
		}, 2},
		{"erase unsupported kind", func(v reflect.Value) int {
			switch v.Kind() {
			case reflect.Array, reflect.Chan, reflect.Pointer:
				return directCap(v)
			default:
				panic(&reflect.ValueError{Method: "reflect.Value.Cap", Kind: reflect.Invalid})
			}
		}, 3},
	} {
		var bad []string
		for _, fixture := range fixtures {
			if got := capResult(impl.capacity, fixture.value); got != fixture.want {
				bad = append(bad, fmt.Sprintf("%s returned %q", fixture.name, got))
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
