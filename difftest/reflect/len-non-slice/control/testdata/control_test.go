package reflect_test

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
	"unicode/utf8"
)

const lengthPointerError = "reflect: call of reflect.Value.Len on ptr to non-array Value"

func lenResult(length func(reflect.Value) int, value reflect.Value) (result string) {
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
	return strconv.Itoa(length(value))
}

type lenControlFixture struct {
	name    string
	value   reflect.Value
	want    string
	prepare func()
}

func lenFixtures() []lenControlFixture {
	type array [6]int
	type namedMap map[int]int
	type namedText string
	var items array
	var empty [0]int
	open := make(chan int, 5)
	open <- 1
	open <- 2
	closed := make(chan int, 5)
	closed <- 1
	closed <- 2
	close(closed)
	private := struct{ c chan int }{make(chan int, 4)}
	m := namedMap{1: 2}
	mapValue := reflect.ValueOf(m)
	text, malformed := namedText("é日"), "A\xff🙂"
	return []lenControlFixture{
		{"named array", reflect.ValueOf(items), strconv.Itoa(len(items)), nil},
		{"empty array", reflect.ValueOf(empty), strconv.Itoa(len(empty)), nil},
		{"live array pointer", reflect.ValueOf(&items), strconv.Itoa(len(items)), nil},
		{"nil array pointer", reflect.ValueOf((*array)(nil)), strconv.Itoa(len(items)), nil},
		{"nil empty array pointer", reflect.ValueOf((*[0]int)(nil)), strconv.Itoa(len(empty)), nil},
		{"partially filled channel", reflect.ValueOf(open), strconv.Itoa(len(open)), nil},
		{"closed receive-only channel", reflect.ValueOf((<-chan int)(closed)), strconv.Itoa(len(closed)), nil},
		{"nil channel", reflect.ValueOf((chan int)(nil)), "0", nil},
		{"unexported channel field", reflect.ValueOf(private).Field(0), strconv.Itoa(len(private.c)), nil},
		{"initial map", mapValue, "1", nil},
		{"map after overwrite and insert", mapValue, "2", func() { m[1] = 9; m[2] = 3 }},
		{"map after deleting both keys", mapValue, "0", func() { delete(m, 1); delete(m, 2) }},
		{"nil map", reflect.ValueOf(namedMap(nil)), "0", nil},
		{"named multibyte string", reflect.ValueOf(text), strconv.Itoa(len(text)), nil},
		{"malformed UTF-8 string", reflect.ValueOf(malformed), strconv.Itoa(len(malformed)), nil},
		{"nil nonarray pointer", reflect.ValueOf((*int)(nil)), "string:" + lengthPointerError, nil},
		{"live nonarray pointer", reflect.ValueOf(new([]int)), "string:" + lengthPointerError, nil},
		{"slice with spare capacity", reflect.ValueOf(make([]int, 2, 7)), "ValueError:reflect.Value.Len:slice", nil},
		{"invalid value", reflect.Value{}, "ValueError:reflect.Value.Len:invalid", nil},
		{"boolean", reflect.ValueOf(true), "ValueError:reflect.Value.Len:bool", nil},
		{"function", reflect.ValueOf(func() {}), "ValueError:reflect.Value.Len:func", nil},
	}
}

func TestGoLeanLenNonSliceControl(t *testing.T) {
	directLen := reflect.GoLeanLenNonSlice
	cached := map[reflect.Value]int{}
	for _, impl := range []struct {
		name     string
		length   func(reflect.Value) int
		failures int
	}{
		{"Go", directLen, 0},
		{"channel capacity", func(v reflect.Value) int {
			if v.Kind() == reflect.Chan {
				return v.Cap()
			}
			return directLen(v)
		}, 3},
		{"zero nil array pointer", func(v reflect.Value) int {
			if v.Kind() == reflect.Pointer && v.IsNil() && v.Type().Elem().Kind() == reflect.Array {
				return 0
			}
			return directLen(v)
		}, 1},
		{"public slice fast path", reflect.Value.Len, 1},
		{"generic pointer error", func(v reflect.Value) int {
			if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() != reflect.Array {
				panic(&reflect.ValueError{Method: "reflect.Value.Len", Kind: reflect.Pointer})
			}
			return directLen(v)
		}, 2},
		{"erase unsupported kind", func(v reflect.Value) int {
			switch v.Kind() {
			case reflect.Array, reflect.Chan, reflect.Map, reflect.String, reflect.Pointer:
				return directLen(v)
			default:
				panic(&reflect.ValueError{Method: "reflect.Value.Len", Kind: reflect.Invalid})
			}
		}, 3},
		{"count string runes", func(v reflect.Value) int {
			if v.Kind() == reflect.String {
				return utf8.RuneCountInString(v.String())
			}
			return directLen(v)
		}, 2},
		{"cache map cardinality", func(v reflect.Value) int {
			if v.Kind() == reflect.Map {
				if size, ok := cached[v]; ok {
					return size
				}
				cached[v] = directLen(v)
				return cached[v]
			}
			return directLen(v)
		}, 2},
	} {
		var bad []string
		fixtures := lenFixtures()
		for _, fixture := range fixtures {
			if fixture.prepare != nil {
				fixture.prepare()
			}
			if got := lenResult(impl.length, fixture.value); got != fixture.want {
				bad = append(bad, fmt.Sprintf("%s returned %q", fixture.name, got))
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
